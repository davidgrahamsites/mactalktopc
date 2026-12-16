"""Package native vector output. No image processing or third-party packages."""

from pathlib import Path
from struct import pack, pack_into, unpack_from
import sys

ROOT = Path(__file__).resolve().parents[1]
WIN_OBJ = ROOT / "icon_windows_amd64.syso"
SIZES = (16, 24, 32, 48, 64, 128, 256)
MAC = {
    "icp4": (16, 1), "ic11": (16, 2), "icp5": (32, 1), "ic12": (32, 2),
    "ic07": (128, 1), "ic13": (128, 2), "ic08": (256, 1), "ic14": (256, 2),
    "ic09": (512, 1), "ic10": (512, 2),
}


def check_png(png, size):
    if png[:8] != b"\x89PNG\r\n\x1a\n" or unpack_from(">II", png, 16) != (size, size):
        raise ValueError(f"Expected {size}x{size} PNG")


def mac_resources(folder):
    """Each ICNS element contains a complete sRGB image rendered at its native size."""
    result = bytearray()
    for tag, (size, scale) in MAC.items():
        name = f"icon_{size}x{size}" + ("@2x" if scale == 2 else "") + ".png"
        png = (folder / "Glidepair.iconset" / name).read_bytes()
        check_png(png, size * scale)
        result += pack(">4sI", tag.encode("ascii"), 8 + len(png)) + png
    return pack(">4sI", b"icns", 8 + len(result)) + result


def windows_resources(folder):
    """Construct the three-level type, resource ID and language directory."""
    icons = {}
    group = bytearray(pack("<HHH", 0, 1, len(SIZES)))
    for num, size in enumerate(SIZES, 1):
        png = (folder / f"{size}.png").read_bytes()
        check_png(png, size)
        icons[num] = {1033: png}
        n = size % 256
        group += pack("<BBBBHHIH", n, n, 0, 0, 1, 32, len(png), num)

    data = bytearray()
    leaves = []

    def branch(items):
        start = len(data)
        data.extend(pack("<IIHHHH", 0, 0, 0, 0, 0, len(items)))
        data.extend(bytes(8 * len(items)))
        for i, (num, node) in enumerate(items.items()):
            entry = start + 16 + i * 8
            if isinstance(node, dict):
                pack_into("<II", data, entry, num, len(data) | 0x80000000)
                branch(node)
            else:
                leaves.append((entry, num, node))

    branch({3: icons, 14: {1: {1033: group}}})
    reloc = bytearray()
    payload = len(data) + len(leaves) * 16
    blobs = bytearray()
    for entry, num, content in leaves:
        pack_into("<II", data, entry, num, len(data))
        # Go's linker rebases these section offsets into executable RVAs.
        reloc += pack("<IIH", len(data), 0, 3)  # IMAGE_REL_AMD64_ADDR32NB
        data += pack("<IIII", payload + len(blobs), len(content), 0, 0)
        blobs += content + bytes(-len(content) % 4)
    data += blobs
    symbols = pack("<8sIhHBB", b".rsrc", 0, 1, 0, 3, 1)
    symbols += pack("<IHHIhBBh", len(data), len(leaves), 0, 0, 0, 0, 0, 0)
    file_header = pack("<HHIIIHH", 0x8664, 1, 0, 60 + len(data) + len(reloc), 2, 0, 0)
    section = pack("<8sIIIIIIHHI", b".rsrc", 0, 0, len(data), 60, 60 + len(data),
                   0, len(leaves), 0, 0x40300040)
    return file_header + section + data + reloc + symbols + pack("<I", 4)


def resources(table, base):
    def read(pos, depth):
        result = {}
        named, count = unpack_from("<HH", table, pos + 12)
        if named or count > 32:
            raise ValueError("Unexpected icon directory")
        for i in range(count):
            num, at = unpack_from("<II", table, pos + 16 + i * 8)
            if depth:
                if not at & 0x80000000:
                    raise ValueError("Expected another directory")
                result[num] = read(at & 0x7fffffff, depth - 1)
            else:
                address, length = unpack_from("<II", table, at)
                begin = address - base
                if begin < 0 or begin + length > len(table):
                    raise ValueError("Incorrect resource offset")
                result[num] = table[begin:begin + length]
        return result
    return read(0, 2)


def verify_pe(path):
    exe = path.read_bytes()
    header, = unpack_from("<I", exe, 0x3c)
    marker, arch, count = unpack_from("<4sHH", exe, header)
    if marker != b"PE\0\0" or arch != 0x8664:
        raise ValueError("Expected Windows amd64 PE")
    option_size, = unpack_from("<H", exe, header + 20)
    base, size = unpack_from("<II", exe, header + 24 + 128)
    for i in range(count):
        pos = header + 24 + option_size + 40 * i
        name, _, addr, _, raw = unpack_from("<8sIIII", exe, pos)
        if name.rstrip(b"\0") == b".rsrc" and addr == base:
            actual = resources(exe[raw:raw + size], base)
            break
    else:
        raise ValueError("Missing resource section")
    if actual != resources(WIN_OBJ.read_bytes()[60:], 0):
        raise ValueError("Linked resources do not match Glidepair artwork")
    group = actual[14][1][1033]
    if unpack_from("<HHH", group) != (0, 1, len(SIZES)):
        raise ValueError("Invalid group icon")
    for i, pixels in enumerate(SIZES):
        w, h, _, _, planes, bits, length, num = unpack_from("<BBBBHHIH", group, 6 + 14 * i)
        png = actual[3][num][1033]
        if (w or 256, h or 256, planes, bits, length) != (pixels, pixels, 1, 32, len(png)):
            raise ValueError("Icon group and payload disagree")
        check_png(png, pixels)
        if pixels == 256 and png != (ROOT / "panel/icon.png").read_bytes():
            raise ValueError("Panel image differs from executable")
    print(f"{path.name} • RT_GROUP_ICON links to 7 verified RT_ICON images, 16–256 px")


if __name__ == "__main__":
    operation, path = sys.argv[1:]
    if operation == "build":
        tmp = Path(path)
        (tmp / "Glidepair.icns").write_bytes(mac_resources(tmp))
        (tmp / WIN_OBJ.name).write_bytes(windows_resources(tmp))
    elif operation == "verify":
        verify_pe(Path(path))
    else:
        raise SystemExit("Use build <artwork folder> or verify <exe>")
