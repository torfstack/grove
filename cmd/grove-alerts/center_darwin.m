//go:build cgo && !grove_alert_fixture

#import <UserNotifications/UserNotifications.h>

UNUserNotificationCenter *alertCenter(void) {
    return UNUserNotificationCenter.currentNotificationCenter;
}
