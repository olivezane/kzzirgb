"""Copies the device data of the original KZZI RGB Keyboard driver into assets/.

Text files are converted to UTF-8 (the originals are GBK or UTF-16), and the
keyboard pictures, many of which are shared between models, are stored once
under their hash with a map from PID to picture.

usage: python tools/import_assets.py "C:\\Program Files (x86)\\KZZI RGB Keyboard"
"""
import hashlib
import os
import shutil
import sys

src = sys.argv[1]
dst = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'assets')
dst = os.path.normpath(dst)


def text(path):
    b = open(path, 'rb').read()
    if b[:2] in (b'\xff\xfe', b'\xfe\xff'):
        s = b.decode('utf-16')
    elif b[:3] == b'\xef\xbb\xbf':
        s = b[3:].decode('utf-8')
    else:
        try:
            s = b.decode('utf-8')  # a few layouts are UTF-8 without a BOM
        except UnicodeDecodeError:
            s = b.decode('gbk', errors='replace')
    s = s.replace('encoding="utf-16"', 'encoding="utf-8"')
    return s.replace('\r\n', '\n')


def put(rel, s):
    p = os.path.join(dst, rel)
    os.makedirs(os.path.dirname(p), exist_ok=True)
    with open(p, 'w', encoding='utf-8', newline='\n') as f:
        f.write(s)


if os.path.isdir(dst):
    shutil.rmtree(dst)
put('cfg.ini', text(os.path.join(src, 'Cfg.ini')))
for lang in ('sc', 'en'):
    put(f'text/{lang}.xml', text(os.path.join(src, 'Text', lang, 'text.xml')))
    put(f'text/led_{lang}.xml', text(os.path.join(src, 'Dev', lang, 'led.xml')))
for n in os.listdir(os.path.join(src, 'ET')):
    for f in os.listdir(os.path.join(src, 'ET', n)):
        put(f'et/{n}/{f.lower()}', text(os.path.join(src, 'ET', n, f)))

images = {}
lines = []
for pid in sorted(os.listdir(os.path.join(src, 'Dev'))):
    d = os.path.join(src, 'Dev', pid)
    if not os.path.isfile(os.path.join(d, 'KB.ini')):
        continue
    p = pid.upper()
    for root, _, files in os.walk(d):
        for f in files:
            full = os.path.join(root, f)
            rel = os.path.relpath(full, d).replace('\\', '/').lower()
            if f.lower().endswith(('.ini', '.txt')):
                put(f'dev/{p}/{rel}', text(full))
            else:
                b = open(full, 'rb').read()
                h = hashlib.sha1(b).hexdigest()[:12]
                ext = os.path.splitext(f)[1].lower()
                name = h + ext
                if name not in images:
                    images[name] = b
                    os.makedirs(os.path.join(dst, 'img'), exist_ok=True)
                    open(os.path.join(dst, 'img', name), 'wb').write(b)
                lines.append(f'{p} {rel} {name}')
put('img/map.txt', '\n'.join(lines) + '\n')
print('pictures:', len(images), 'MB:', sum(map(len, images.values())) / 1e6)
