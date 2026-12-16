#import <AppKit/AppKit.h>
#import "_cgo_export.h"

static void onClipboardThread(dispatch_block_t action) {
    if (NSThread.isMainThread) action();
    else dispatch_sync(dispatch_get_main_queue(), action);
}

int64_t gpClipboardVersion(void) {
    __block int64_t version = -1;
    onClipboardThread(^{
        @autoreleasepool {
            @try {
                NSPasteboard *board = NSPasteboard.generalPasteboard;
                if (board) version = board.changeCount;
            } @catch (NSException *error) { version = -1; }
        }
    });
    return version;
}

// Publish the marker and plain text together. Do not relay the new Mac
// pasteboard item through Universal Clipboard.
int gpSetClipboardText(char *text, char *origin, int64_t expected) {
    __block int written = 0;
    onClipboardThread(^{
        @autoreleasepool {
            @try {
                NSPasteboardItem *item = [[[NSPasteboardItem alloc] init] autorelease];
                NSData *marker = [NSData dataWithBytes:"1" length:1];
                if (![item setData:marker forType:[NSString stringWithUTF8String:origin]] ||
                    ![item setData:marker forType:@"org.nspasteboard.TransientType"] ||
                    ![item setString:[NSString stringWithUTF8String:text] forType:NSPasteboardTypeString]) return;
                NSPasteboard *board = NSPasteboard.generalPasteboard;
                if (!board || board.changeCount != expected) return;
                NSInteger cleared = [board prepareForNewContentsWithOptions:NSPasteboardContentsCurrentHostOnly];
                if (cleared < 0 || cleared != board.changeCount) return;
                written = [board writeObjects:@[item]];
            } @catch (NSException *error) { written = 0; }
        }
    });
    return written;
}

// Read content only after validating the exact version and every type. A
// provider can supply data lazily, so check the version once more afterwards.
int gpClipboardText(int64_t version, unsigned char *bytes, int capacity) {
    __block int count = 0;
    onClipboardThread(^{
        @autoreleasepool {
            @try {
                NSPasteboard *board = NSPasteboard.generalPasteboard;
                if (!board || board.changeCount != version) return;
                NSArray<NSPasteboardItem *> *items = board.pasteboardItems;
                if (items.count != 1) return;
                NSPasteboardItem *item = items.firstObject;
                if (![item.types containsObject:NSPasteboardTypeString]) return;
                for (NSString *type in board.types) {
                    // AppKit synthesizes these compatibility aliases on the
                    // board. Never accept them in place of a declared type.
                    if ([item.types containsObject:NSPasteboardTypeURL] &&
                        ([type isEqual:@"CorePasteboardFlavorType 0x75726C20"] ||
                         [type isEqual:@"dyn.ah62d4rv4gu8yc6durvwwaznwmuuha2pxsvw0e55bsmwca7d3sbwu"])) continue;
                    if ([item.types containsObject:@"public.url-name"] &&
                        [type isEqual:@"CorePasteboardFlavorType 0x75726C6E"]) continue;
                    if ([item.types containsObject:@"public.utf16-external-plain-text"] &&
                        [type isEqual:@"CorePasteboardFlavorType 0x75743136"]) continue;
                    if (!goGlideTextFlavor((char *)type.UTF8String)) return;
                }
                for (NSString *type in item.types) {
                    if (!goGlideTextFlavor((char *)type.UTF8String)) return;
                }
                if (board.changeCount != version) return;
                NSData *text = [item dataForType:NSPasteboardTypeString];
                if (text.length == 0 || text.length > capacity || board.changeCount != version) return;
                if ([item.types containsObject:NSPasteboardTypeURL] || [board.types containsObject:NSPasteboardTypeURL]) {
                    NSString *s = [[[NSString alloc] initWithData:text encoding:NSUTF8StringEncoding] autorelease];
                    NSURL *url = [NSURL URLWithString:s];
                    NSString *scheme = url.scheme.lowercaseString;
                    if (!url.host.length || url.user || url.password ||
                        !([scheme isEqual:@"http"] || [scheme isEqual:@"https"])) return;
                }
                memcpy(bytes, text.bytes, text.length);
                count = (int)text.length;
            } @catch (NSException *error) { count = 0; }
        }
    });
    return count;
}
