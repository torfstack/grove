#import <Foundation/Foundation.h>
#import <Security/Security.h>
#import <LocalAuthentication/LocalAuthentication.h>

OSStatus groveCredential(const char *account, const void *input, size_t length,
                         void **output, size_t *size) {
    @autoreleasepool {
        LAContext *context = [[[LAContext alloc] init] autorelease];
        context.interactionNotAllowed = YES;
        NSMutableDictionary *query = [NSMutableDictionary dictionaryWithDictionary:@{
            (id)kSecClass: (id)kSecClassGenericPassword,
            (id)kSecAttrService: @"org.torfstack.grove.oauth",
            (id)kSecAttrAccount: [NSString stringWithUTF8String:account],
            (id)kSecUseAuthenticationContext: context
        }];
        if (output) {
            query[(id)kSecReturnData] = @YES;
            CFTypeRef result = NULL;
            OSStatus status = SecItemCopyMatching((CFDictionaryRef)query, &result);
            if (status != errSecSuccess) return status;
            NSData *data = (NSData *)result;
            *size = data.length;
            *output = malloc(*size);
            if (*output) memcpy(*output, data.bytes, *size);
            CFRelease(result);
            return *output ? errSecSuccess : errSecAllocate;
        }
        if (!input) return SecItemDelete((CFDictionaryRef)query);
        NSData *data = [NSData dataWithBytes:input length:length];
        NSDictionary *change = @{(id)kSecValueData: data};
        OSStatus status = SecItemUpdate((CFDictionaryRef)query, (CFDictionaryRef)change);
        if (status != errSecItemNotFound) return status;
        [query addEntriesFromDictionary:change];
        return SecItemAdd((CFDictionaryRef)query, NULL);
    }
}
