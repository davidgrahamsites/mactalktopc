// Draw the same two pointers at native icon sizes. Use larger margins in the macOS Dock.
import CoreGraphics
import Foundation
import ImageIO

let rgb = CGColorSpace(name: CGColorSpace.sRGB)!
func ink(_ value: UInt32, _ a: CGFloat = 1) -> CGColor {
    let components = [16, 8, 0].map { CGFloat((value >> $0) & 255) / 255 } + [a]
    return CGColor(colorSpace: rgb, components: components)!
}
func pt(_ x: CGFloat, _ y: CGFloat) -> CGPoint { CGPoint(x: x, y: y) }

func paint(_ canvas: CGContext, _ path: CGPath, _ colors: [CGColor], _ start: CGPoint, _ end: CGPoint) {
    let ramp = CGGradient(colorsSpace: rgb, colors: colors as CFArray, locations: nil)!
    canvas.saveGState()
    canvas.addPath(path)
    canvas.clip()
    canvas.drawLinearGradient(ramp, start: start, end: end,
                              options: [.drawsBeforeStartLocation, .drawsAfterEndLocation])
    canvas.restoreGState()
}

func enamel() -> CGPath {
    let p = CGMutablePath()
    p.move(to: pt(365,0))
    p.addLine(to: pt(635,0))
    p.addCurve(to: pt(1000,365), control1: pt(925,0), control2: pt(1000,75))
    p.addLine(to: pt(1000,635))
    p.addCurve(to: pt(635,1000), control1: pt(1000,925), control2: pt(925,1000))
    p.addLine(to: pt(365,1000))
    p.addCurve(to: pt(0,635), control1: pt(75,1000), control2: pt(0,925))
    p.addLine(to: pt(0,365))
    p.addCurve(to: pt(365,0), control1: pt(0,75), control2: pt(75,0))
    p.closeSubpath()
    return p
}

func pointer(_ flip: Bool, small: Bool) -> CGPath {
    // Keep the slot between the two arrowheads open at 16 px.
    let pts = [pt(102,101),pt(145,697),pt(261,553),pt(377,796),pt(501,735),
               pt(384,492),pt(small ? 537 : 566,small ? 441 : 454)]
    let p = CGMutablePath()
    let n = pts.count
    for i in 0..<n {
        let a = pts[(i+n-1)%n], b = pts[i], c = pts[(i+1)%n]
        let offset: CGFloat = i == 0 ? 47 : 23
        func inset(_ to: CGPoint) -> CGPoint {
            let t = offset / hypot(to.x-b.x,to.y-b.y)
            let x = b.x + (to.x-b.x)*t, y = b.y + (to.y-b.y)*t
            return flip ? pt(1000-x,1000-y) : pt(x,y)
        }
        if i == 0 { p.move(to: inset(a)) } else { p.addLine(to: inset(a)) }
        p.addQuadCurve(to: inset(c), control: flip ? pt(1000-b.x,1000-b.y) : b)
    }
    p.closeSubpath()
    return p
}

func draw(_ c: CGContext, _ size: Int, _ mac: Bool) {
    let small = size <= 32
    let edge: CGFloat = mac ? (small ? 56 : 93) : (small ? 16 : 38)
    c.translateBy(x: edge,y: edge)
    let ratio = (1024 - 2*edge) / 1000
    c.scaleBy(x: ratio, y: ratio)
    let tile = enamel()
    c.saveGState()
    if !small {
        c.setShadow(offset: CGSize(width: 0, height: -13), blur: 27, color: ink(0x041939,0.37))
    }
    c.addPath(tile); c.setFillColor(ink(0x061a4b)); c.fillPath()
    c.restoreGState()
    c.saveGState()
    c.addPath(tile)
    c.clip()
    paint(c,tile,[ink(0x26abff),ink(0x1162ff),ink(0x113dbe),ink(0x071856)],
          pt(340,0),pt(690,1000))
    let glow = CGGradient(colorsSpace: rgb,
        colors: [ink(0x62edff,0.68),ink(0x2aaaff,0)] as CFArray, locations: nil)!
    c.drawRadialGradient(glow, startCenter: pt(120,50), startRadius: 0,
                         endCenter: pt(120,50), endRadius: 740, options: [])
    if !small {
        let rim = tile.copy(strokingWithWidth: 14, lineCap: .round, lineJoin: .round, miterLimit: 1)
        paint(c,rim,[ink(0xddffff,0.85),ink(0x82bcff,0.2),ink(0x021340,0.74)],pt(0,0),pt(0,940))
    }
    c.restoreGState()
    for orange in [false,true] {
        let mark = pointer(orange,small: small)
        c.saveGState()
        if !small {
            c.setShadow(offset: CGSize(width: 0, height: -17), blur: 36, color: ink(0x000f48,0.65))
            c.translateBy(x: 0,y: 9)
        }
        c.addPath(mark)
        c.setFillColor(ink(orange ? 0xbd3509 : 0x638bdf)); c.fillPath()
        c.restoreGState()
        let colors = orange ? [ink(0xffcd73),ink(0xff8c29),ink(0xff5718)] :
                              [ink(0xffffff),ink(0xf8feff),ink(0xb8dcff)]
        paint(c,mark,colors,pt(260,orange ? 240 : 175),pt(577,orange ? 886 : 755))
        if !small {
            let rim = mark.copy(strokingWithWidth: 5, lineCap: .round, lineJoin: .round, miterLimit: 1)
            paint(c,rim,[ink(0xffffff,0.92),ink(0xffffff,0.06)],pt(470,222),pt(560,843))
        }
    }
}

func bitmap(_ size: Int) -> CGContext {
    CGContext(data: nil,width: size,height: size,bitsPerComponent: 8,bytesPerRow: 0,
              space: rgb,bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
}

func render(_ size: Int, _ mac: Bool, _ name: String) {
    let samples = max(1536,size*2)
    let c = bitmap(samples)
    c.translateBy(x: 0,y: CGFloat(samples))
    c.scaleBy(x: CGFloat(samples)/1024,y: -CGFloat(samples)/1024)
    draw(c,size,mac)
    let dest = bitmap(size)
    dest.interpolationQuality = .high
    dest.draw(c.makeImage()!,in: CGRect(x: 0,y: 0,width: size,height: size))
    let dir = URL(fileURLWithPath: CommandLine.arguments[1],isDirectory: true)
    let png = CGImageDestinationCreateWithURL(dir.appendingPathComponent(name) as CFURL,
                                              "public.png" as CFString,1,nil)!
    CGImageDestinationAddImage(png,dest.makeImage()!,nil)
    precondition(CGImageDestinationFinalize(png))
}

for size in [16,32,128,256,512] {
    render(size,true,"Glidepair.iconset/icon_\(size)x\(size).png")
    render(size*2,true,"Glidepair.iconset/icon_\(size)x\(size)@2x.png")
}
for size in [16,24,32,48,64,128,256] {
    render(size,false,"\(size).png")
}
