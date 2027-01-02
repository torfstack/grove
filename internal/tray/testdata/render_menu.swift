import AppKit

let app = NSApplication.shared
let paths = CommandLine.arguments.dropFirst()
precondition(paths.count == 7)
var renders = Set<Data>()
for appearance in [NSAppearance.Name.aqua, .darkAqua] {
    let theme = NSAppearance(named: appearance)!
    theme.performAsCurrentDrawingAppearance {
        let button = NSButton(frame: NSRect(x: 0, y: 0, width: 24, height: 24))
        button.isBordered = false
        button.appearance = theme
        button.imagePosition = .imageOnly
        for path in paths {
            let icon = NSImage(contentsOfFile: path)!
            icon.isTemplate = true
            icon.size = NSSize(width: 18, height: 18)
            button.image = icon
            let rep = button.bitmapImageRepForCachingDisplay(in: button.bounds)!
            button.cacheDisplay(in: button.bounds, to: rep)
            let pixels = Data(bytes: rep.bitmapData!, count: rep.bytesPerRow * rep.pixelsHigh)
            guard pixels.contains(where: { $0 != 0 }), renders.insert(pixels).inserted else {
                print("Empty or repeated render", appearance.rawValue, URL(fileURLWithPath: path).lastPathComponent)
                exit(1)
            }
        }
        print(appearance.rawValue, paths.count, "distinct menu renders")
    }
}
