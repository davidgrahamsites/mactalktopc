"""Exercise the AppKit adapter against a unique pasteboard using no user data."""

from pathlib import Path
import subprocess
import tempfile

source = r"""
#import <AppKit/AppKit.h>
static NSPasteboard *testBoard;
#define GP_MEDIA_BOARD testBoard
#import "media_darwin.m"

#define ORIGIN "local.glidepair.clipboard-origin"
#define MAX_BYTES (64 << 20)
#define MAX_PIXELS 40000000

static void check(BOOL condition, const char *name) {
    if (!condition) {
        NSLog(@"board types %@", testBoard.types);
        for (NSPasteboardItem *item in testBoard.pasteboardItems) NSLog(@"item types %@", item.types);
        fprintf(stderr, "FAIL: %s\n", name);
        [testBoard releaseGlobally];
        exit(1);
    }
    printf("PASS: %s\n", name);
}

static BOOL put(NSArray *items) {
    [testBoard clearContents];
    return [testBoard writeObjects:items];
}

static NSData *get(int kind, int64_t version, int maxPixels) {
    int image = 0, size = 0;
    void *bytes = gpReadMedia(version, 32, MAX_BYTES, maxPixels, &image, &size);
    if (!bytes) return nil;
    NSData *data = [NSData dataWithBytesNoCopy:bytes length:size freeWhenDone:YES];
    return image == kind ? data : nil;
}

static BOOL rejected(void) {
    int image = 0, size = 0;
    void *bytes = gpReadMedia(testBoard.changeCount, 32, MAX_BYTES, MAX_PIXELS, &image, &size);
    BOOL blocked = !bytes && !size;
    free(bytes);
    return blocked;
}

static NSPasteboardItem *entry(NSData *data, NSString *type) {
    NSPasteboardItem *item = [[[NSPasteboardItem alloc] init] autorelease];
    [item setData:data forType:type];
    return item;
}

int main(int argc, char **argv) {
    @autoreleasepool {
        testBoard = [NSPasteboard pasteboardWithUniqueName];
        if (!testBoard) return 2;
        NSBitmapImageRep *rep = [[NSBitmapImageRep alloc]
            initWithBitmapDataPlanes:NULL pixelsWide:3 pixelsHigh:2 bitsPerSample:8
            samplesPerPixel:4 hasAlpha:YES isPlanar:NO colorSpaceName:NSDeviceRGBColorSpace
            bytesPerRow:0 bitsPerPixel:0];
        memset(rep.bitmapData, 255, rep.bytesPerRow * rep.pixelsHigh);
        rep.bitmapData[0] = 0;
        NSData *tiff = rep.TIFFRepresentation;
        NSData *png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
        [rep release];
        for (NSString *type in @[NSPasteboardTypeTIFF, NSPasteboardTypePNG]) {
            NSData *original = [type isEqual:NSPasteboardTypeTIFF] ? tiff : png;
            check(put(@[entry(original,type)]), "create clipboard image");
            int64_t version = testBoard.changeCount;
            NSData *encoded = get(1,version,MAX_PIXELS);
            NSBitmapImageRep *decoded = [NSBitmapImageRep imageRepWithData:encoded];
            check(encoded && decoded.pixelsWide==3 && decoded.pixelsHigh==2 &&
                !memcmp(encoded.bytes,"\x89PNG\r\n\x1a\n",8), "preserve image dimensions as PNG");
            check(!get(1,version,5), "reject pixel overrun");
            check(!get(1,version-1,MAX_PIXELS), "reject stale image read");
        }
        NSImage *image = [[[NSImage alloc] initWithData:png] autorelease];
        check(image && put(@[image]) && get(1,testBoard.changeCount,MAX_PIXELS),
              "read AppKit image copy");
        NSData *garbage = [@"not an image" dataUsingEncoding:NSUTF8StringEncoding];
        check(put(@[entry(garbage,NSPasteboardTypePNG)]) && rejected(), "reject broken image");
        int64_t unchanged = testBoard.changeCount;
        check(!gpWriteMedia(garbage.bytes,garbage.length,1,32,MAX_PIXELS,ORIGIN,unchanged) &&
              unchanged==testBoard.changeCount, "reject broken write before replacing");
        for (NSString *marker in @[@"org.nspasteboard.ConcealedType", @"org.nspasteboard.TransientType",
             @ORIGIN, @"unknown.password-format", @"com.example.unknown"]) {
            NSPasteboardItem *img = entry(png,NSPasteboardTypePNG);
            [img setString:@"1" forType:marker];
            check(put(@[img]) && rejected(), "image protection marker");
        }
        int64_t old = testBoard.changeCount;
        check(!gpWriteMedia(png.bytes,png.length,1,32,MAX_PIXELS,ORIGIN,old-1) &&
              old==testBoard.changeCount, "reject stale image write");
        check(gpWriteMedia(png.bytes,png.length,1,32,MAX_PIXELS,ORIGIN,old), "write image");
        check(rejected() && [testBoard.types containsObject:@ORIGIN] &&
              [testBoard.types containsObject:NSPasteboardTypeTIFF] &&
              [testBoard.types containsObject:NSPasteboardTypePNG], "image paste and echo suppression");
        check([testBoard readObjectsForClasses:@[NSImage.class] options:@{}].count==1,
              "image is readable by AppKit");
        NSMutableArray *urls = [NSMutableArray array];
        NSMutableData *expected = [NSMutableData data];
        NSString *base = [NSString stringWithUTF8String:argv[1]];
        for (NSString *name in @[@"one #1.txt",@"two % β.txt"]) {
            NSString *path = [base stringByAppendingPathComponent:name];
            [urls addObject:[NSURL fileURLWithPath:path isDirectory:NO]];
            [expected appendBytes:path.UTF8String length:strlen(path.UTF8String)+1];
        }
        check(put(urls), "copy local file URLs");
        check([get(0,testBoard.changeCount,MAX_PIXELS) isEqualToData:expected],
              "read multiple file paths in order");
        old = testBoard.changeCount;
        check(!gpWriteMedia(expected.bytes,expected.length,0,1,MAX_PIXELS,ORIGIN,old) &&
              old==testBoard.changeCount, "reject excess files before replacing");
        check(gpWriteMedia(expected.bytes,expected.length,0,32,MAX_PIXELS,ORIGIN,old),
              "write multiple files");
        NSArray *roundTrip = [testBoard readObjectsForClasses:@[NSURL.class]
                              options:@{NSPasteboardURLReadingFileURLsOnlyKey:@YES}];
        check([roundTrip isEqual:urls] && rejected(), "file paste and echo suppression");
        NSPasteboardItem *finder = [[[NSPasteboardItem alloc] init] autorelease];
        [finder setString:[urls[0] absoluteString] forType:NSPasteboardTypeFileURL];
        [finder setString:@"sample" forType:@"com.apple.finder.pboard"];
        [finder setString:@"one #1.txt" forType:NSPasteboardTypeString];
        NSData *single = put(@[finder]) ? get(0,testBoard.changeCount,MAX_PIXELS) : nil;
        const char *path = [urls[0] path].UTF8String;
        check(single.length == strlen(path)+1 && !memcmp(single.bytes,path,single.length),
              "prefer Finder URL to text");
        NSPasteboardItem *network = [[[NSPasteboardItem alloc] init] autorelease];
        [network setString:@"file://server/remote.file" forType:NSPasteboardTypeFileURL];
        check(put(@[network]) && rejected(), "reject remote URL");
        NSPasteboardItem *hidden = [[[NSPasteboardItem alloc] init] autorelease];
        [hidden setString:[urls[0] absoluteString] forType:NSPasteboardTypeFileURL];
        [hidden setString:@"1" forType:@"org.nspasteboard.ConcealedType"];
        check(put(@[urls[1],hidden]) && rejected(), "reject entire private selection");
        check(put(@[urls[0],entry(png,NSPasteboardTypePNG)]) && rejected(), "reject mixed selection");
        [testBoard releaseGlobally];
    }
    return 0;
}
"""

with tempfile.TemporaryDirectory(prefix="glidepair-mac-media-") as directory:
    root = Path(directory)
    layout = Path(__file__).resolve().parent
    (root / "test.m").write_text(source)
    for name in ("one #1.txt", "two % β.txt"):
        (root / name).write_text("sample")
    subprocess.run(["xcrun", "clang", "-fblocks", "-I", str(layout), "-framework", "AppKit",
                    "-framework", "ImageIO", "-framework", "CoreGraphics",
                    str(root / "test.m"), "-o", str(root / "test")], check=True)
    subprocess.run([str(root / "test"), str(root)], check=True)
