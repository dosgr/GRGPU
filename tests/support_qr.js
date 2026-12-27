// SPDX-License-Identifier: AGPL-3.0-only
const fs = require('fs')
const zlib = require('zlib')
const jsQR = require('../ui/jsQR.js')

function decodePNG(buf) {
  if (buf.slice(0, 8).toString('hex') !== '89504e470d0a1a0a') throw new Error('png')
  let off = 8, width = 0, height = 0, bit = 0, color = 0
  const chunks = []
  while (off < buf.length) {
    const len = buf.readUInt32BE(off)
    const type = buf.slice(off + 4, off + 8).toString()
    const data = buf.slice(off + 8, off + 8 + len)
    if (type === 'IHDR') {
      width = data.readUInt32BE(0); height = data.readUInt32BE(4)
      bit = data[8]; color = data[9]
      if (data[12] !== 0) throw new Error('interlace')
    } else if (type === 'IDAT') chunks.push(data)
    else if (type === 'IEND') break
    off += 12 + len
  }
  if (bit !== 1 || color !== 0) throw new Error('expected 1-bit gray qr')
  const raw = zlib.inflateSync(Buffer.concat(chunks))
  const stride = Math.ceil(width / 8)
  const rows = []
  let src = 0
  for (let y = 0; y < height; y++) {
    const filter = raw[src++]
    const row = Buffer.from(raw.slice(src, src + stride))
    src += stride
    const prev = y ? rows[y - 1] : Buffer.alloc(stride)
    for (let i = 0; i < stride; i++) {
      const left = i ? row[i - 1] : 0
      const up = prev[i]
      const ul = i ? prev[i - 1] : 0
      if (filter === 1) row[i] = (row[i] + left) & 255
      else if (filter === 2) row[i] = (row[i] + up) & 255
      else if (filter === 3) row[i] = (row[i] + Math.floor((left + up) / 2)) & 255
      else if (filter === 4) {
        const p = left + up - ul
        const pa = Math.abs(p - left), pb = Math.abs(p - up), pc = Math.abs(p - ul)
        row[i] = (row[i] + (pa <= pb && pa <= pc ? left : pb <= pc ? up : ul)) & 255
      } else if (filter !== 0) throw new Error('filter ' + filter)
    }
    rows.push(row)
  }
  const rgba = new Uint8ClampedArray(width * height * 4)
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      const on = (rows[y][x >> 3] >> (7 - (x & 7))) & 1
      const v = on ? 255 : 0
      const i = (y * width + x) * 4
      rgba[i] = rgba[i + 1] = rgba[i + 2] = v
      rgba[i + 3] = 255
    }
  }
  return {width, height, rgba}
}

const expect = {
  bitcoin: 'bc1qaa9nqzsff4lfxv8krynxye8vdfy887pym3sklr',
  revolut: 'https://revolut.me/stream',
  facebook: 'https://www.facebook.com/kekempanos/support/'
}
for (const [name, want] of Object.entries(expect)) {
  const img = decodePNG(fs.readFileSync('ui/support/qr/' + name + '.png'))
  const got = jsQR(img.rgba, img.width, img.height)
  if (!got || got.data !== want) {
    console.error(name, got && got.data)
    process.exit(1)
  }
  console.log(name, 'PASS', want)
}
