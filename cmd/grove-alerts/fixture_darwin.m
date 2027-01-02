//go:build cgo && grove_alert_fixture

#import <AppKit/AppKit.h>
#import <UserNotifications/UserNotifications.h>

// Stand in for Notification Center without registering for real alerts.
@interface FixtureCenter : NSObject
@end

@implementation FixtureCenter
- (void)setDelegate:(id<UNUserNotificationCenterDelegate>)delegate {
    if (!self.identifier) return;
    dispatch_async(dispatch_get_main_queue(), ^{
        [delegate userNotificationCenter:(id)self didReceiveNotificationResponse:(id)self
                  withCompletionHandler:^{ }];
    });
}
- (NSString *)identifier { return NSProcessInfo.processInfo.environment[@"GROVE_TEST_CLICK"]; }
- (NSString *)actionIdentifier { return UNNotificationDefaultActionIdentifier; }
- (id)notification { return self; }
- (id)request { return self; }
- (void)requestAuthorizationWithOptions:(UNAuthorizationOptions)options completionHandler:(void (^)(BOOL, NSError *))done {
    done(NO, nil);
}
@end

UNUserNotificationCenter *alertCenter(void) { return (id)[FixtureCenter new]; }
