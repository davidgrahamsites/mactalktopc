#import <AppKit/AppKit.h>
#import <ImageIO/ImageIO.h>
#import <ScreenCaptureKit/ScreenCaptureKit.h>
#import "_cgo_export.h"

// Keep global Quartz units. The main display starts at zero. Other origins can be negative.
int gpDisplays(GlideScreen *out, int count) {
    CGDirectDisplayID displays[32];
    uint32_t found = 0;
    if (CGGetActiveDisplayList(32, displays, &found) != kCGErrorSuccess) return 0;
    CGDirectDisplayID mainID = CGMainDisplayID();
    int used = 0;
    for (uint32_t i = 0; i < found && used < count; i++) {
        CGDirectDisplayID screen = displays[i];
        if (CGDisplayMirrorsDisplay(screen) != kCGNullDirectDisplay) continue;
        CGRect bounds = CGDisplayBounds(screen);
        if (CGRectIsEmpty(bounds)) continue;
        int percent = 100;
        CGDisplayModeRef mode = CGDisplayCopyDisplayMode(screen);
        if (mode) {
            size_t width = CGDisplayModeGetWidth(mode);
            if (width) percent = (int)lround(100.0 * CGDisplayModeGetPixelWidth(mode) / width);
            CGDisplayModeRelease(mode);
        }
        int slot = used++;
        if (screen == mainID && slot) {
            out[slot] = out[0];
            slot = 0;
        }
        out[slot] = (GlideScreen){screen, bounds.origin.x, bounds.origin.y, bounds.size.width,
                                  bounds.size.height, screen == mainID, percent};
    }
    return used;
}

static void encodeJPEG(CGImageRef image, NSMutableData *data) {
    CGImageDestinationRef output = CGImageDestinationCreateWithData(
        (CFMutableDataRef)data, CFSTR("public.jpeg"), 1, NULL);
    if (!output) return;
    NSDictionary *options = @{(id)kCGImageDestinationLossyCompressionQuality:@0.72};
    CGImageDestinationAddImage(output, image, (CFDictionaryRef)options);
    if (!CGImageDestinationFinalize(output)) data.length = 0;
    CFRelease(output);
}

// The completion blocks own their data even after a timeout. Never pass a Go pointer into them.
static void capturePrimary(CGDirectDisplayID primary, NSConditionLock *done,
                           NSMutableData *jpeg) API_AVAILABLE(macos(14.0)) {
    [SCShareableContent getShareableContentExcludingDesktopWindows:YES onScreenWindowsOnly:YES
        completionHandler:^(SCShareableContent *content, NSError *error) {
        @autoreleasepool {
            SCDisplay *screen = nil;
            for (SCDisplay *candidate in content.displays) {
                if (candidate.displayID == primary) { screen = candidate; break; }
            }
            if (!screen || error || !screen.width || !screen.height) {
                [done lock];
                [done unlockWithCondition:1];
                return;
            }
            SCContentFilter *filter = [[SCContentFilter alloc] initWithDisplay:screen
                                                             excludingWindows:@[]];
            SCStreamConfiguration *config = [[SCStreamConfiguration alloc] init];
            double scale = MIN(1.0, 1280.0 / MAX(screen.width, screen.height));
            config.width = MAX(1, lround(screen.width * scale));
            config.height = MAX(1, lround(screen.height * scale));
            config.showsCursor = YES;
            [SCScreenshotManager captureImageWithFilter:filter configuration:config
                 completionHandler:^(CGImageRef image, NSError *failure) {
                @autoreleasepool {
                    if (image && !failure) encodeJPEG(image, jpeg);
                    [done lock];
                    [done unlockWithCondition:1];
                }
            }];
            [filter release];
            [config release];
        }
    }];
}

void *gpCapture(int *length) {
    @autoreleasepool {
        if (@available(macOS 14.0, *)) {
            if (!gpUnlocked()) return NULL;
            if (!CGPreflightScreenCaptureAccess()) {
                dispatch_async(dispatch_get_main_queue(), ^{ CGRequestScreenCaptureAccess(); });
                return NULL;
            }
            CGDirectDisplayID primary = CGMainDisplayID();
            NSConditionLock *done = [[[NSConditionLock alloc] initWithCondition:0] autorelease];
            NSMutableData *jpeg = [NSMutableData data];
            capturePrimary(primary, done, jpeg);
            if (![done lockWhenCondition:1 beforeDate:[NSDate dateWithTimeIntervalSinceNow:2]]) {
                return NULL;
            }
            [done unlock];
            if (jpeg.length == 0 || jpeg.length > INT_MAX || primary != CGMainDisplayID() ||
                !gpUnlocked() || !CGPreflightScreenCaptureAccess()) return NULL;
            void *result = malloc(jpeg.length);
            if (!result) return NULL;
            memcpy(result, jpeg.bytes, jpeg.length);
            *length = (int)jpeg.length;
            return result;
        }
        return NULL;
    }
}
