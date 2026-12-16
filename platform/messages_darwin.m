#import <AppKit/AppKit.h>
#import <WebKit/WebKit.h>

// The menu-bar application has no Edit menu to dispatch these key equivalents.
@interface GlidepairMessagesWindow : NSWindow <WKNavigationDelegate, WKUIDelegate>
@property (copy) NSURL *startURL;
@end

@implementation GlidepairMessagesWindow

- (BOOL)performKeyEquivalent:(NSEvent *)event {
    NSUInteger flags = event.modifierFlags & NSEventModifierFlagDeviceIndependentFlagsMask;
    NSString *key = event.charactersIgnoringModifiers.lowercaseString;
    if (flags == NSEventModifierFlagCommand) {
        if ([key isEqualToString:@"w"]) { [self performClose:nil]; return YES; }
        if ([key isEqualToString:@"m"]) { [self performMiniaturize:nil]; return YES; }
        NSString *action = @{@"x":@"cut:", @"c":@"copy:", @"v":@"paste:",
                             @"a":@"selectAll:", @"z":@"undo:"}[key];
        if (action && [NSApp sendAction:NSSelectorFromString(action) to:nil from:self]) return YES;
    } else if (flags == (NSEventModifierFlagShift | NSEventModifierFlagCommand) &&
               [key isEqualToString:@"z"]) {
        if ([NSApp sendAction:@selector(redo:) to:nil from:self]) return YES;
    }
    return [super performKeyEquivalent:event];
}

- (void)webView:(WKWebView *)view runOpenPanelWithParameters:(WKOpenPanelParameters *)params
 initiatedByFrame:(WKFrameInfo *)frame completionHandler:(void (^)(NSArray<NSURL *> *))complete {
    if (!frame.mainFrame || self.attachedSheet) { complete(nil); return; }
    NSOpenPanel *picker = [NSOpenPanel openPanel];
    picker.canChooseDirectories = NO;
    picker.canChooseFiles = YES;
    picker.allowsMultipleSelection = NO;
    picker.prompt = @"Attach";
    [picker beginSheetModalForWindow:self completionHandler:^(NSModalResponse result) {
        complete(result == NSModalResponseOK ? picker.URLs : nil);
    }];
}

// Only our authenticated document may run in the window. A deliberate link
// click can leave the app through the user's default browser.
- (void)webView:(WKWebView *)view decidePolicyForNavigationAction:(WKNavigationAction *)action
 decisionHandler:(void (^)(WKNavigationActionPolicy))decide {
    NSURL *url = action.request.URL;
    if (action.targetFrame.mainFrame && [url isEqual:self.startURL]) {
        decide(WKNavigationActionPolicyAllow);
        return;
    }
    NSString *scheme = url.scheme.lowercaseString;
    if (action.navigationType == WKNavigationTypeLinkActivated && action.sourceFrame.mainFrame &&
        url.host.length && !url.user && !url.password &&
        ([scheme isEqualToString:@"https"] || [scheme isEqualToString:@"http"])) {
        [NSWorkspace.sharedWorkspace openURL:url];
    }
    decide(WKNavigationActionPolicyCancel);
}

- (void)webViewWebContentProcessDidTerminate:(WKWebView *)view {
    [view loadRequest:[NSURLRequest requestWithURL:self.startURL]];
}

- (void)webView:(WKWebView *)view didFailProvisionalNavigation:(WKNavigation *)navigation
      withError:(NSError *)error {
    if (error.code == NSURLErrorCancelled) return;
    [self orderOut:nil];
    [NSWorkspace.sharedWorkspace openURL:self.startURL];
}
@end

// Closing the window hides its contents. Reopening keeps the active thread and
// unfinished draft intact. Only the main queue touches AppKit and WebKit.
void gpShowMessages(const char *url) {
    NSString *address = [[NSString alloc] initWithUTF8String:url];
    dispatch_async(dispatch_get_main_queue(), ^{
        static GlidepairMessagesWindow *window;
        if (!window) {
            NSWindowStyleMask style = NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                                      NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable;
            window = [[GlidepairMessagesWindow alloc] initWithContentRect:NSMakeRect(0, 0, 930, 640)
                            styleMask:style backing:NSBackingStoreBuffered defer:NO];
            window.title = @"Glidepair Messages";
            window.releasedWhenClosed = NO;
            window.contentMinSize = NSMakeSize(360, 440);
            [window center];
            [window setFrameAutosaveName:@"GlidepairMessages"];
            WKWebViewConfiguration *config = [[WKWebViewConfiguration alloc] init];
            WKWebView *view = [[WKWebView alloc] initWithFrame:window.contentView.bounds
                                                 configuration:config];
            view.navigationDelegate = window;
            view.UIDelegate = window;
            window.contentView = view;
            [view release];
            [config release];
        }
        WKWebView *view = (WKWebView *)window.contentView;
        NSURL *page = [NSURL URLWithString:address];
        if (![window.startURL isEqual:page] || (!view.loading && !view.URL)) {
            window.startURL = page;
            [view loadRequest:[NSURLRequest requestWithURL:page]];
        }
        if (window.miniaturized) [window deminiaturize:nil];
        [NSApp activateIgnoringOtherApps:YES];
        [window makeKeyAndOrderFront:nil];
        [window makeFirstResponder:view];
    });
    [address release];
}
