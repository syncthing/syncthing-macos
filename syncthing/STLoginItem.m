#include "STLoginItem.h"
#import <ServiceManagement/ServiceManagement.h>

@implementation STLoginItem

+ (void)addAppAsLoginItem {
    if ([self wasAppAddedAsLoginItem]) return;

    if (@available(macOS 13.0, *)) {
        NSError *error = nil;
        if (![SMAppService.mainAppService registerAndReturnError:&error]) {
            NSLog(@"Failed to register login item: %@", error);
        }
    } else {
        [self legacyAddAppAsLoginItem];
    }
}

+ (BOOL)wasAppAddedAsLoginItem {
    if (@available(macOS 13.0, *)) {
        return SMAppService.mainAppService.status == SMAppServiceStatusEnabled;
    } else {
        return [self legacyWasAppAddedAsLoginItem];
    }
}

+ (void)deleteAppFromLoginItem {
    if (@available(macOS 13.0, *)) {
        if (SMAppService.mainAppService.status == SMAppServiceStatusNotRegistered) return;

        NSError *error = nil;
        if (![SMAppService.mainAppService unregisterAndReturnError:&error]) {
            NSLog(@"Failed to unregister login item: %@", error);
        }
    } else {
        [self legacyDeleteAppFromLoginItem];
    }
}

#pragma mark - macOS 12 fallback

// SMAppService is only available from macOS 13. On macOS 12 the deprecated
// LSSharedFileList API is still the only way to add the app itself (without
// a helper bundle) as a login item.
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"

+ (void)legacyAddAppAsLoginItem {
    CFURLRef url = (__bridge CFURLRef)[NSURL fileURLWithPath:[[NSBundle mainBundle] bundlePath]];

    LSSharedFileListRef loginItems = LSSharedFileListCreate(NULL, kLSSharedFileListSessionLoginItems, NULL);
    if (loginItems) {
        LSSharedFileListItemRef item = LSSharedFileListInsertItemURL(loginItems,
                                                                     kLSSharedFileListItemLast, NULL, NULL,
                                                                     url, NULL, NULL);
        if (item) {
            CFRelease(item);
        }
        CFRelease(loginItems);
    }
}

// Calls block for every login item that points to this app bundle.
+ (void)legacyEnumerateAppLoginItems:(void (^)(LSSharedFileListRef loginItems, LSSharedFileListItemRef item))block {
    NSString *appPath = [[NSBundle mainBundle] bundlePath];

    LSSharedFileListRef loginItems = LSSharedFileListCreate(NULL, kLSSharedFileListSessionLoginItems, NULL);
    if (!loginItems) return;

    UInt32 seedValue;
    CFArrayRef loginItemsArray = LSSharedFileListCopySnapshot(loginItems, &seedValue);
    if (loginItemsArray) {
        for (id item in (__bridge NSArray *)loginItemsArray) {
            LSSharedFileListItemRef itemRef = (__bridge LSSharedFileListItemRef)item;
            CFURLRef url = LSSharedFileListItemCopyResolvedURL(itemRef, 0, NULL);
            if (url) {
                if ([[(__bridge NSURL *)url path] isEqualToString:appPath]) {
                    block(loginItems, itemRef);
                }
                CFRelease(url);
            }
        }
        CFRelease(loginItemsArray);
    }
    CFRelease(loginItems);
}

+ (BOOL)legacyWasAppAddedAsLoginItem {
    __block BOOL found = NO;
    [self legacyEnumerateAppLoginItems:^(LSSharedFileListRef loginItems, LSSharedFileListItemRef item) {
        found = YES;
    }];
    return found;
}

+ (void)legacyDeleteAppFromLoginItem {
    [self legacyEnumerateAppLoginItems:^(LSSharedFileListRef loginItems, LSSharedFileListItemRef item) {
        LSSharedFileListItemRemove(loginItems, item);
    }];
}

#pragma clang diagnostic pop

@end
