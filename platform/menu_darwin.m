#import <AppKit/AppKit.h>
#import <stdatomic.h>
#import <stdlib.h>
#import "_cgo_export.h"

static const NSInteger addressTag = 100;

@interface GlidepairMenuActions : NSObject <NSMenuDelegate>
@end

@implementation GlidepairMenuActions
- (void)menuNeedsUpdate:(NSMenu *)menu {
    char *label = goGlideMenuAddress();
    [menu itemWithTag:addressTag].title = [NSString stringWithUTF8String:label];
    free(label);
}

- (void)performMenuAction:(NSMenuItem *)sender {
    goGlideMenu((int)sender.tag);
}
@end

static GlidepairMenuActions *actions;
static NSStatusItem *item;
static _Atomic int status, unread;

static void refreshIndicator(void) {
    if (!item) return;
    NSString *label = @[@"", @"Control", @"Sharing", @"Control + Sharing"][atomic_load(&status)];
    int count = atomic_load(&unread);
    NSString *badge = count == 100 ? @"99+" : [NSString stringWithFormat:@"%d", count];
    [item.menu itemWithTag:1].title = count ? [NSString stringWithFormat:@"Messages (%@)", badge] : @"Messages";
    if (count) {
        label = label.length ? [NSString stringWithFormat:@"%@ • %@", label, badge] : badge;
    }
    NSStatusBarButton *button = item.button;
    button.title = !button.image && !label.length ? @"Glidepair" : label;
    button.imagePosition = label.length ? NSImageLeft : NSImageOnly;
    if (!button.image) button.imagePosition = NSNoImage;
    button.toolTip = label.length ? [@"Glidepair • " stringByAppendingString:label] : @"Glidepair";
    if (count) button.toolTip = [button.toolTip stringByAppendingString:@" unread"];
    button.accessibilityLabel = button.toolTip;
}

void gpIndicator(int state) {
    if (atomic_exchange(&status, state) == state) return;
    dispatch_async(dispatch_get_main_queue(), ^{ refreshIndicator(); });
}

void gpUnread(int count) {
    if (atomic_exchange(&unread, count) == count) return;
    dispatch_async(dispatch_get_main_queue(), ^{ refreshIndicator(); });
}

void gpMenuInstall(void) {
    item = [[NSStatusBar.systemStatusBar statusItemWithLength:NSVariableStatusItemLength] retain];
    if (@available(macOS 11.0, *)) {
        NSImage *symbol = [NSImage imageWithSystemSymbolName:@"arrow.left.arrow.right"
                                    accessibilityDescription:@"Glidepair"];
        symbol.template = YES;
        item.button.image = symbol;
    }
    actions = [GlidepairMenuActions new];
    NSMenu *menu = [[NSMenu alloc] initWithTitle:@"Glidepair"];
    menu.delegate = actions;
    NSMenuItem *address = [menu addItemWithTitle:@"Mac IPv4" action:NULL keyEquivalent:@""];
    address.tag = addressTag;
    address.enabled = NO;
    [menu addItem:NSMenuItem.separatorItem];
    NSArray *titles = @[@"Open Glidepair", @"Messages", @"Stop control and sharing",
                        @"Check for updates…", @"Quit Glidepair"];
    for (NSInteger index = 0; index < titles.count; index++) {
        if (index == 2 || index == 3) [menu addItem:NSMenuItem.separatorItem];
        NSMenuItem *command = [menu addItemWithTitle:titles[index]
                              action:@selector(performMenuAction:) keyEquivalent:@""];
        command.target = actions;
        command.tag = index;
    }
    item.menu = menu;
    [menu release];
    refreshIndicator();
}
