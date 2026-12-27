# Desktop control persistence

Accepted for the pre-release Linux desktop.

Keep the existing daemon as the single scheduler. Desktop-generated periodic configurations explicitly opt into rereading settings between attempts. While idle the daemon checks once per second, trading local filesystem reads for bounded latency without a new socket or a second writer. Profile and registry changes require restart. Standalone schedules keep their startup configuration.

The setup lock serializes desktop changes. A separate profile settings lease excludes attempts during direction or scope changes. Pause and manual requests can be written during a transfer. Atomic config replacement persists intent across desktop exits. The attempt record acknowledges the request number. Restart always reconciles unless paused.
