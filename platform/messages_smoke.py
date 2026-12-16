"""Run from the project root on a Mac with a login session and Xcode tools."""

import http.server
import json
import mimetypes
import pathlib
import plistlib
import subprocess
import tempfile
import threading

root = pathlib.Path(__file__).resolve().parents[1]
assets = {"messages.html", "messages.js", "messages.css", "icon.png",
          "message-threads.js", "message-view.js", "api.js"}


class Fixture(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        path = self.path[1:]
        if path.startswith("messages?") and self.headers.get("X-Edge") == "fixture":
            post = dict(ID="a" * 32, Thread="b" * 32, Title="Sample",
                        Creator="Windows", Author="Windows", Read=True, At=1234,
                        Text="https://example.invalid/messages",
                        File=dict(Name="sample.mov", Size=2**31))
            payload = json.dumps(dict(Mac=True, Ready=True, Online=True, Generation="fixture",
                                      Revision="1", Posts=[post])).encode()
            content_type = "application/json"
        elif path in assets:
            content_type = mimetypes.guess_type(path)[0]
            payload = (root / "panel" / path).read_bytes()
        else:
            self.send_error(404)
            return
        self.send_response(200)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'")
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)


# Compile the production window with an in-process observer in place of the
# user's default browser. Test clicks must never open an external web page.
fixture = r"""
#import <AppKit/AppKit.h>
#import <WebKit/WebKit.h>

static NSURL *opened;
@interface Observer : NSObject
+ (Observer *)sharedWorkspace;
- (BOOL)openURL:(NSURL *)url;
@end
@implementation Observer
+ (Observer *)sharedWorkspace { return [[[Observer alloc] init] autorelease]; }
- (BOOL)openURL:(NSURL *)url { opened = [url copy]; return YES; }
@end

#define NSWorkspace Observer
#import "messages_darwin.m"

static void require(BOOL result, const char *name) {
    if (!result) { fprintf(stderr, "FAIL: %s\n", name); exit(1); }
    printf("PASS: %s\n", name);
}

int main(int argc, char **argv) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        gpShowMessages(argv[1]);
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 12 * NSEC_PER_SEC), dispatch_get_main_queue(), ^{
            require(NO, "WebKit startup");
        });
        [NSTimer scheduledTimerWithTimeInterval:0.1 repeats:YES block:^(NSTimer *timer) {
            if (opened) require(NO, "no browser fallback");
            for (NSWindow *window in NSApp.windows) {
                if (![window isKindOfClass:GlidepairMessagesWindow.class]) continue;
                WKWebView *view = (WKWebView *)window.contentView;
                if (view.loading || !view.title.length) continue;
                [timer invalidate];
                require([view.title isEqualToString:@"Glidepair Messages"], "native window loaded");
                NSString *check = @"(async () => {"
                    "for (let n=0; n<50 && !document.querySelector('#log a'); n++)"
                    "  await new Promise(resolve => setTimeout(resolve, 100));"
                    "const transfer = new DataTransfer();"
                    "transfer.items.add(new File(['sample'], 'drop.txt'));"
                    "document.querySelector('#chat').dispatchEvent(new DragEvent('drop', {dataTransfer:transfer}));"
                    "return sessionStorage.glidepair === 'fixture' && location.pathname === '/messages.html' && !location.hash"
                    " && document.querySelector('#title').textContent === 'Sample'"
                    " && document.querySelector('#chips').textContent.includes('drop.txt')"
                    " && !!document.querySelector('button[data-action=save]')"
                    " && document.querySelector('header img').naturalWidth > 0; })()";
                [view callAsyncJavaScript:[@"return " stringByAppendingString:check] arguments:@{}
                                  inFrame:nil inContentWorld:WKContentWorld.pageWorld
                       completionHandler:^(id value, NSError *error) {
                    require(!error && [value boolValue], "session, icon, thread, Save and synthetic file drop");
                    [window performClose:nil];
                    require(!window.visible, "close hides window");
                    gpShowMessages(argv[1]);
                    dispatch_async(dispatch_get_main_queue(), ^{
                        require(window.visible && window.contentView == view, "reopen same view");
                        [view evaluateJavaScript:@"document.querySelector('#log a').click()"
                               completionHandler:^(id ignored, NSError *err) {
                            require(!err, "link click");
                            dispatch_after(dispatch_time(DISPATCH_TIME_NOW, NSEC_PER_SEC), dispatch_get_main_queue(), ^{
                                require([opened.absoluteString isEqualToString:@"https://example.invalid/messages"],
                                        "external browser handoff");
                                require([view.URL.path isEqualToString:@"/messages.html"], "retain local page");
                                [window orderOut:nil];
                                exit(0);
                            });
                        }];
                    });
                }];
                break;
            }
        }];
        [NSApp run];
    }
}
"""


def run():
    with tempfile.TemporaryDirectory(prefix="glidepair-window-") as stage:
        bundle = pathlib.Path(stage, "WindowTest.app", "Contents")
        binary = bundle / "MacOS" / "WindowTest"
        binary.parent.mkdir(parents=True)
        info = plistlib.loads((root / "packaging/Info.plist").read_bytes())
        info.update(CFBundleExecutable="WindowTest", CFBundleIdentifier="local.glidepair.window-test",
                    CFBundleName="WindowTest", CFBundleDisplayName="WindowTest")
        (bundle / "Info.plist").write_bytes(plistlib.dumps(info))
        subprocess.run(["xcrun", "clang", "-x", "objective-c", "-I", str(root / "platform"),
                        "-framework", "AppKit", "-framework", "WebKit", "-o", str(binary), "-"],
                       input=fixture.encode(), check=True)
        with http.server.HTTPServer(("127.0.0.1", 0), Fixture) as server:
            threading.Thread(target=server.serve_forever, daemon=True).start()
            url = f"http://127.0.0.1:{server.server_port}/messages.html#fixture"
            subprocess.run([binary, url], timeout=20, check=True)


if __name__ == "__main__":
    run()
