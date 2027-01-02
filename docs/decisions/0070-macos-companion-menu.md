# Mac Companion window and login lifecycle

Implemented for [GROV-157](https://torfstack.atlassian.net/browse/GROV-157).
Interactive login acceptance remains open.

The sync build uses one Wails instance per canonical desktop configuration
directory. Its menu uses the shared tray status presentation and template
icons. Closing the window hides it. Opening the app again focuses the same
window. Quitting the UI leaves the independently managed helper running.
Only an explicit stop request terminates and unloads the verified job.

Keep [manual loading and ownership checks](0069-macos-desktop-agent.md).
The Companion asks for login startup only in Settings after setup.
Once setup completes, the verified private login plist is the preference.
A second saved boolean could disagree with the filesystem after a crash.
An interrupted change can be checked by reopening Settings. Reject foreign,
redirected or modified files. Allow turning off login startup while the
verified service is inactive.

When a job was loaded at login, launchd retains its source path after the
login copy is removed. For that exact missing path the desktop controller
checks the matching private runtime plist instead. It still verifies the
loaded invocation, configured helper, daemon configuration, profile and
running PID against the lease. A present but invalid login file prevents
control. Standalone tray verification still requires the source plist.
