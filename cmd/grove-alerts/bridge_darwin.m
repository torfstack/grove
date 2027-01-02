//go:build cgo

#import <AppKit/AppKit.h>
#import <UserNotifications/UserNotifications.h>
#include "_cgo_export.h"

extern UNUserNotificationCenter *alertCenter(void);

// A click can arrive while a different account's request is in flight.
static dispatch_group_t work;
static int result;
static BOOL sending;

static void finish(int status) {
    dispatch_async(dispatch_get_main_queue(), ^{
        result = status;
        dispatch_group_leave(work);
    });
}

static void exitWhenIdle(void) {
    dispatch_group_notify(work, dispatch_get_main_queue(), ^{ exit(result); });
}

@interface GroveAlerts : NSObject <UNUserNotificationCenterDelegate>
@end

@implementation GroveAlerts
- (void)userNotificationCenter:(UNUserNotificationCenter *)center
       willPresentNotification:(UNNotification *)notification
         withCompletionHandler:(void (^)(UNNotificationPresentationOptions))done {
    done(UNNotificationPresentationOptionBanner | UNNotificationPresentationOptionList);
}

- (void)userNotificationCenter:(UNUserNotificationCenter *)center
didReceiveNotificationResponse:(UNNotificationResponse *)response
         withCompletionHandler:(void (^)(void))done {
    dispatch_group_enter(work);
    NSString *identifier = response.notification.request.identifier;
    int account = accountForAlert((char *)identifier.UTF8String);
    if (!account || ![response.actionIdentifier isEqual:UNNotificationDefaultActionIdentifier]) {
        done();
        dispatch_group_leave(work);
        if (!sending) exitWhenIdle();
        return;
    }
    if (!sending) exitWhenIdle();
    dispatch_async(dispatch_get_main_queue(), ^{
        NSURL *helpers = NSBundle.mainBundle.bundleURL.URLByDeletingLastPathComponent;
        NSURL *app = helpers.URLByDeletingLastPathComponent.URLByDeletingLastPathComponent;
        if (![helpers.lastPathComponent isEqual:@"Helpers"] || ![app.pathExtension isEqual:@"app"]) {
            done();
            dispatch_group_leave(work);
            return;
        }
        NSWorkspaceOpenConfiguration *config = NSWorkspaceOpenConfiguration.configuration;
        config.createsNewApplicationInstance = YES;
        config.arguments = @[@"--account", @(account).stringValue];
        [NSWorkspace.sharedWorkspace openApplicationAtURL:app configuration:config
            completionHandler:^(NSRunningApplication *running, NSError *error) {
                done();
                if (sending) dispatch_group_leave(work);
                else finish(error ? 1 : 0);
            }];
    });
}
@end

static void post(UNUserNotificationCenter *center, NSString *identifier, NSString *title, NSString *body) {
    [center requestAuthorizationWithOptions:UNAuthorizationOptionAlert completionHandler:^(BOOL granted, NSError *error) {
        if (!granted || error) {
            finish(1);
            return;
        }
        UNMutableNotificationContent *content = [UNMutableNotificationContent new];
        content.title = title;
        content.body = body;
        UNNotificationRequest *request = [UNNotificationRequest requestWithIdentifier:identifier content:content trigger:nil];
        [center addNotificationRequest:request withCompletionHandler:^(NSError *err) { finish(err ? 1 : 0); }];
        [content release];
    }];
}

void runAlerts(const char *identifier, const char *title, const char *body) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        GroveAlerts *delegate = [GroveAlerts new];
        UNUserNotificationCenter *center = alertCenter();
        work = dispatch_group_create();
        sending = identifier != NULL;
        if (sending) dispatch_group_enter(work);
        center.delegate = delegate;
        if (identifier) {
            exitWhenIdle();
            NSString *key = @(identifier);
            if (*title) {
                post(center, key, @(title), @(body));
            } else {
                [center removePendingNotificationRequestsWithIdentifiers:@[key]];
                [center removeDeliveredNotificationsWithIdentifiers:@[key]];
                [center getDeliveredNotificationsWithCompletionHandler:^(NSArray *items) { finish(0); }];
            }
        }
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 60 * NSEC_PER_SEC), dispatch_get_main_queue(), ^{ exit(1); });
        [NSApp run];
        [delegate release];
    }
}
