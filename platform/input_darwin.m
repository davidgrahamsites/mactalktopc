#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>
#import <Carbon/Carbon.h>
#import <IOKit/hidsystem/IOLLEvent.h>
#import <stdatomic.h>
#import "_cgo_export.h"

static CFMachPortRef tap;
static CFRunLoopSourceRef tapSource;
static _Atomic int running, protectedSession, sleeping;
static const int64_t injectedTag = 0x474C494445504149LL;

int gpUnlocked(void) {
    if (sleeping || IsSecureEventInputEnabled()) return 0;
    CFDictionaryRef session = CGSessionCopyCurrentDictionary();
    if (!session) return 0;
    bool ok = CFDictionaryGetValue(session, kCGSessionOnConsoleKey) == kCFBooleanTrue &&
              CFDictionaryGetValue(session, kCGSessionLoginDoneKey) == kCFBooleanTrue &&
              CFDictionaryGetValue(session, CFSTR("CGSSessionScreenIsLocked")) != kCFBooleanTrue;
    CFRelease(session);
    return ok;
}

static int authorized(void) {
    return AXIsProcessTrusted() && CGPreflightPostEventAccess() && CGPreflightListenEventAccess();
}

int gpReady(void) {
    return running && !protectedSession && authorized();
}

GPInputAccess gpInputAccess(void) {
    if (protectedSession || !gpUnlocked()) return (GPInputAccess){.protectedSession = 1};
    return (GPInputAccess){
        .running = running,
        .accessibility = AXIsProcessTrusted(),
        .monitoring = CGPreflightListenEventAccess(),
        .post = CGPreflightPostEventAccess(),
    };
}

// The hide count belongs to this process. Balance only our own successful
// hide. The tap suppresses physical motion independently of visibility.
static BOOL cursorHidden;
static void setCursorHidden(BOOL hide) {
    if (cursorHidden == hide) return;
    CGError err = hide ? CGDisplayHideCursor(kCGNullDirectDisplay) :
                         CGDisplayShowCursor(kCGNullDirectDisplay);
    if (err == kCGErrorSuccess) cursorHidden = hide;
}

void gpRefreshForwarding(void) {
    // Recheck ownership on the main thread. An earlier queued hide must
    // never override a later return, Escape, lock or disconnection.
    dispatch_async(dispatch_get_main_queue(), ^{
        setCursorHidden(running && !sleeping && !protectedSession && goGlideForwarding());
    });
}

// The menu app stays in the background. Keep the source at the seam without
// changing the foreground app, cursor association, system clip or mouse speed.
// A warp does not create an input event. Never post a compensating mouse move.
int gpPinSource(double x, double y) {
    if (!running || protectedSession || sleeping || IsSecureEventInputEnabled() ||
        !isfinite(x) || !isfinite(y)) return 0;
    return CGWarpMouseCursorPosition(CGPointMake(x, y)) == kCGErrorSuccess;
}

int gpPointerPosition(double *x, double *y) {
    if (!running || protectedSession || sleeping || IsSecureEventInputEnabled()) return 0;
    CGEventRef sample = CGEventCreate(NULL);
    if (!sample) return 0;
    CGPoint point = CGEventGetLocation(sample);
    CFRelease(sample);
    *x = point.x;
    *y = point.y;
    return isfinite(point.x) && isfinite(point.y);
}

int gpInputNeutral(void) {
    if (!gpReady() || !gpUnlocked()) return 0;
    const CGEventFlags modifiers = kCGEventFlagMaskShift | kCGEventFlagMaskControl |
        kCGEventFlagMaskAlternate | kCGEventFlagMaskCommand | kCGEventFlagMaskSecondaryFn;
    const CGEventSourceStateID sources[] = {kCGEventSourceStateHIDSystemState,
                                            kCGEventSourceStateCombinedSessionState};
    for (int i = 0; i < 2; ++i) {
        if (CGEventSourceFlagsState(sources[i]) & modifiers) return 0;
        for (int button = 0; button < 5; ++button) {
            if (CGEventSourceButtonState(sources[i], button)) return 0;
        }
    }
    return 1;
}

int gpReleased(int kind, int value) {
    if (!gpReady() || !gpUnlocked()) return 0;
    if (kind == GPButton) {
        return !CGEventSourceButtonState(kCGEventSourceStateHIDSystemState, value) &&
               !CGEventSourceButtonState(kCGEventSourceStateCombinedSessionState, value);
    }
    return kind == GPKey && !CGEventSourceKeyState(kCGEventSourceStateHIDSystemState, value) &&
           !CGEventSourceKeyState(kCGEventSourceStateCombinedSessionState, value);
}

static void stopRouting(void) {
    setCursorHidden(NO);
    goGlideEvent(GPStop, 0, 0, 0, 0, 0, 0);
}

static unsigned sideFlag(int key) {
    switch (key) {
        case 54: return NX_DEVICERCMDKEYMASK;
        case 55: return NX_DEVICELCMDKEYMASK;
        case 56: return NX_DEVICELSHIFTKEYMASK;
        case 57: return kCGEventFlagMaskAlphaShift;
        case 58: return NX_DEVICELALTKEYMASK;
        case 59: return NX_DEVICELCTLKEYMASK;
        case 60: return NX_DEVICERSHIFTKEYMASK;
        case 61: return NX_DEVICERALTKEYMASK;
        case 62: return NX_DEVICERCTLKEYMASK;
        default: return 0;
    }
}

static CGEventRef handleInput(CGEventTapProxy proxy, CGEventType type,
                              CGEventRef event, void *context) {
    if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
        running = 0;
        stopRouting();
        return event;
    }
    if (!running || protectedSession || !event ||
        CGEventGetIntegerValueField(event, kCGEventSourceUserData) == injectedTag ||
        CGEventGetIntegerValueField(event, kCGEventSourceUnixProcessID) > 0) return event;
    CGPoint p = CGEventGetLocation(event);
    int kind, value = 0, down = 0, dx = 0, dy = 0;
    switch (type) {
        case kCGEventMouseMoved: case kCGEventLeftMouseDragged:
        case kCGEventRightMouseDragged: case kCGEventOtherMouseDragged:
            kind = GPMove;
            // Use deltas even when macOS clamps the on-screen position.
            dx = (int)CGEventGetIntegerValueField(event, kCGMouseEventDeltaX);
            dy = (int)CGEventGetIntegerValueField(event, kCGMouseEventDeltaY);
            break;
        case kCGEventLeftMouseDown: case kCGEventRightMouseDown: case kCGEventOtherMouseDown:
        case kCGEventLeftMouseUp: case kCGEventRightMouseUp: case kCGEventOtherMouseUp:
            kind = GPButton;
            value = (int)CGEventGetIntegerValueField(event, kCGMouseEventButtonNumber) + 1;
            if (value < 1 || value > 3) return event;
            down = type == kCGEventLeftMouseDown || type == kCGEventRightMouseDown ||
                   type == kCGEventOtherMouseDown;
            break;
        case kCGEventScrollWheel:
            kind = GPWheel;
            dy = (int)CGEventGetIntegerValueField(event, kCGScrollWheelEventDeltaAxis1);
            break;
        case kCGEventKeyDown: case kCGEventKeyUp: case kCGEventFlagsChanged:
            kind = GPKey;
            value = (int)CGEventGetIntegerValueField(event, kCGKeyboardEventKeycode);
            down = type == kCGEventKeyDown;
            if (type == kCGEventFlagsChanged) {
                unsigned mask = sideFlag(value);
                if (!mask) return event;
                down = (CGEventGetFlags(event) & mask) != 0;
                if (value == 57) {
                    // Caps Lock toggles instead of reporting a momentary key.
                    int swallow = goGlideEvent(GPKey, 0, 0, 0, 0, value, 1);
                    goGlideEvent(GPKey, 0, 0, 0, 0, value, 0);
                    return swallow ? NULL : event;
                }
            }
            break;
        default: return event;
    }
    return goGlideEvent(kind, floor(p.x), floor(p.y), dx, dy, value, down) ? NULL : event;
}

static void installTap(void) {
    if (!authorized() || running) return;
    if (tap && !CFMachPortIsValid(tap)) {
        CFRunLoopRemoveSource(CFRunLoopGetMain(), tapSource, kCFRunLoopCommonModes);
        CFRelease(tapSource);
        CFRelease(tap);
        tap = NULL;
    }
    if (!tap) {
        CGEventMask mask = CGEventMaskBit(kCGEventMouseMoved) |
            CGEventMaskBit(kCGEventLeftMouseDown) | CGEventMaskBit(kCGEventLeftMouseUp) |
            CGEventMaskBit(kCGEventRightMouseDown) | CGEventMaskBit(kCGEventRightMouseUp) |
            CGEventMaskBit(kCGEventOtherMouseDown) | CGEventMaskBit(kCGEventOtherMouseUp) |
            CGEventMaskBit(kCGEventLeftMouseDragged) | CGEventMaskBit(kCGEventRightMouseDragged) |
            CGEventMaskBit(kCGEventOtherMouseDragged) | CGEventMaskBit(kCGEventScrollWheel) |
            CGEventMaskBit(kCGEventKeyDown) | CGEventMaskBit(kCGEventKeyUp) |
            CGEventMaskBit(kCGEventFlagsChanged);
        tap = CGEventTapCreate(kCGSessionEventTap, kCGHeadInsertEventTap,
                               kCGEventTapOptionDefault, mask, handleInput, NULL);
        if (!tap) return;
        tapSource = CFMachPortCreateRunLoopSource(NULL, tap, 0);
        CFRunLoopAddSource(CFRunLoopGetMain(), tapSource, kCFRunLoopCommonModes);
    }
    CGEventTapEnable(tap, true);
    running = CGEventTapIsEnabled(tap);
}

void gpRequest(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!AXIsProcessTrusted()) {
            AXIsProcessTrustedWithOptions((CFDictionaryRef)@{(id)kAXTrustedCheckOptionPrompt:@YES});
        } else if (!CGPreflightListenEventAccess()) {
            CGRequestListenEventAccess();
        } else if (!CGPreflightPostEventAccess()) {
            CGRequestPostEventAccess();
        }
        installTap();
    });
}

static void displayChange(CGDirectDisplayID display, CGDisplayChangeSummaryFlags flags, void *data) {
    dispatch_async(dispatch_get_main_queue(), ^{ stopRouting(); });
}

static void pollSession(void) {
    int locked = !gpUnlocked();
    if (locked && !protectedSession) {
        protectedSession = 1;
        stopRouting();
    }
    protectedSession = locked;
    if (running && (!authorized() || !CGEventTapIsEnabled(tap))) {
        running = 0;
        stopRouting();
    }
    if (!running && !locked) installTap();
    if (cursorHidden && (!running || locked || !goGlideForwarding())) setCursorHidden(NO);
}

void gpRun(void) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        gpMenuInstall();
        CGDisplayRegisterReconfigurationCallback(displayChange, NULL);
        NSNotificationCenter *center = NSWorkspace.sharedWorkspace.notificationCenter;
        [center addObserverForName:NSWorkspaceScreensDidSleepNotification object:nil
             queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) {
                 sleeping = 1;
                 pollSession();
             }];
        [center addObserverForName:NSWorkspaceScreensDidWakeNotification object:nil
             queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) {
                 sleeping = 0;
                 pollSession();
             }];
        pollSession();
        [NSTimer scheduledTimerWithTimeInterval:0.25 repeats:YES block:^(NSTimer *timer) {
            pollSession();
        }];
        [NSApp run];
        setCursorHidden(NO);
    }
}

// Called under Go's postMu only, independently of the input tap.
static CGEventSourceRef source;
static unsigned sideKeys, buttons;
static CGEventFlags keyFlags(void) {
    CGEventFlags flags = sideKeys;
    if (sideKeys & (sideFlag(54)|sideFlag(55))) flags |= kCGEventFlagMaskCommand;
    if (sideKeys & (sideFlag(56)|sideFlag(60))) flags |= kCGEventFlagMaskShift;
    if (sideKeys & (sideFlag(58)|sideFlag(61))) flags |= kCGEventFlagMaskAlternate;
    if (sideKeys & (sideFlag(59)|sideFlag(62))) flags |= kCGEventFlagMaskControl;
    return flags;
}

static CGEventRef buttonEvent(int index, int down) {
    const CGEventType press[] = {kCGEventLeftMouseDown,kCGEventRightMouseDown,kCGEventOtherMouseDown};
    const CGEventType release[] = {kCGEventLeftMouseUp,kCGEventRightMouseUp,kCGEventOtherMouseUp};
    CGEventRef sample = CGEventCreate(NULL);
    if (!sample) return NULL;
    CGPoint pos = CGEventGetLocation(sample);
    CFRelease(sample);
    CGEventRef event = CGEventCreateMouseEvent(source, down ? press[index] : release[index], pos, index);
    if (event && down) buttons |= 1u << index;
    if (event) CGEventSetIntegerValueField(event, kCGMouseEventClickState, 1);
    return event;
}

int gpInject(int kind, int x, int y, int value, int down) {
    bool release = !down && (kind == GPButton || kind == GPKey);
    // Drop our local drag/modifier state even when the system refuses a
    // release. The worker records that up for independent recovery checks.
    if (release && kind == GPKey) sideKeys &= ~sideFlag(value);
    if (release && kind == GPButton) buttons &= ~(1u << (value-1));
    if (protectedSession || sleeping || IsSecureEventInputEnabled() ||
        (!running && !release) || (kind != GPMove && !gpUnlocked()) ||
        (release && !CGPreflightPostEventAccess())) return 0;
    if (!source) {
        source = CGEventSourceCreate(kCGEventSourceStatePrivate);
        if (!source) return 0;
        CGEventSourceSetLocalEventsSuppressionInterval(source, 0);
    }
    CGEventRef event = NULL;
    switch (kind) {
        case GPKey:
            event = CGEventCreateKeyboardEvent(source, value, down);
            if (event && down) sideKeys |= sideFlag(value);
            if (event && sideFlag(value)) CGEventSetType(event, kCGEventFlagsChanged);
            break;
        case GPMove: {
            CGEventType type = kCGEventMouseMoved;
            CGMouseButton button = kCGMouseButtonLeft;
            if (buttons & 1) type = kCGEventLeftMouseDragged;
            else if (buttons & 2) { type = kCGEventRightMouseDragged; button = kCGMouseButtonRight; }
            else if (buttons & 4) { type = kCGEventOtherMouseDragged; button = kCGMouseButtonCenter; }
            event = CGEventCreateMouseEvent(source, type, CGPointMake(x,y), button);
            break;
        }
        case GPButton: event = buttonEvent(value-1, down); break;
        case GPWheel: event = CGEventCreateScrollWheelEvent(source, kCGScrollEventUnitLine, 1, value); break;
    }
    if (!event) return 0;
    CGEventSetFlags(event, keyFlags());
    CGEventSetIntegerValueField(event, kCGEventSourceUserData, injectedTag);
    CGEventPost(kCGHIDEventTap,event);
    CFRelease(event);
    return 1;
}
