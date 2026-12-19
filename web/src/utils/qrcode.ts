/**
 * Minimal zero-dependency QR Code generator (Byte mode, ECC Level L, Versions 1..6).
 * Produces an ISO/IEC 18004 compliant boolean matrix & crisp SVG string for LAN URLs (up to 134 bytes).
 */

interface VersionSpec {
  version: number
  size: number
  dataCodewords: number
  ecPerBlock: number
  blocks: number
  alignCenters: number[]
}

const VERSIONS: VersionSpec[] = [
  { version: 1, size: 21, dataCodewords: 19, ecPerBlock: 7, blocks: 1, alignCenters: [] },
  { version: 2, size: 25, dataCodewords: 34, ecPerBlock: 10, blocks: 1, alignCenters: [6, 18] },
  { version: 3, size: 29, dataCodewords: 55, ecPerBlock: 15, blocks: 1, alignCenters: [6, 22] },
  { version: 4, size: 33, dataCodewords: 80, ecPerBlock: 20, blocks: 1, alignCenters: [6, 26] },
  { version: 5, size: 37, dataCodewords: 108, ecPerBlock: 26, blocks: 1, alignCenters: [6, 30] },
  { version: 6, size: 41, dataCodewords: 136, ecPerBlock: 18, blocks: 2, alignCenters: [6, 34] },
]

const GF_EXP = new Uint8Array(512)
const GF_LOG = new Uint8Array(256)
{
  let x = 1
  for (let i = 0; i < 255; i++) {
    GF_EXP[i] = x
    GF_LOG[x] = i
    x <<= 1
    if (x & 0x100) x ^= 0x11d
  }
  for (let i = 255; i < 512; i++) {
    GF_EXP[i] = GF_EXP[i - 255] ?? 0
  }
}

function gfMul(a: number, b: number): number {
  if (a === 0 || b === 0) return 0
  const idx = (GF_LOG[a] ?? 0) + (GF_LOG[b] ?? 0)
  return GF_EXP[idx] ?? 0
}

function rsGeneratorPoly(degree: number): number[] {
  let poly: number[] = [1]
  for (let i = 0; i < degree; i++) {
    const next = new Array<number>(poly.length + 1).fill(0)
    const factor = GF_EXP[i] ?? 0
    for (let j = 0; j < poly.length; j++) {
      const pj = poly[j] ?? 0
      next[j] = (next[j] ?? 0) ^ pj
      next[j + 1] = (next[j + 1] ?? 0) ^ gfMul(pj, factor)
    }
    poly = next
  }
  return poly
}

function rsRemainder(data: number[], ecLen: number): number[] {
  const gen = rsGeneratorPoly(ecLen)
  const msg = [...data, ...new Array<number>(ecLen).fill(0)]
  for (let i = 0; i < data.length; i++) {
    const coef = msg[i] ?? 0
    if (coef !== 0) {
      for (let j = 1; j < gen.length; j++) {
        msg[i + j] = (msg[i + j] ?? 0) ^ gfMul(gen[j] ?? 0, coef)
      }
    }
  }
  return msg.slice(data.length)
}

function encodeDataCodewords(bytes: Uint8Array, spec: VersionSpec): number[] {
  const bits: number[] = []
  const pushBits = (val: number, len: number) => {
    for (let i = len - 1; i >= 0; i--) {
      bits.push((val >> i) & 1)
    }
  }
  pushBits(0b0100, 4)
  pushBits(bytes.length, 8)
  for (const b of bytes) {
    pushBits(b, 8)
  }
  const capacityBits = spec.dataCodewords * 8
  const term = Math.min(4, capacityBits - bits.length)
  pushBits(0, term)
  while (bits.length % 8 !== 0) {
    bits.push(0)
  }
  const out: number[] = []
  for (let i = 0; i < bits.length; i += 8) {
    let b = 0
    for (let j = 0; j < 8; j++) b = (b << 1) | (bits[i + j] ?? 0)
    out.push(b)
  }
  const padBytes = [0xec, 0x11] as const
  let pi = 0
  while (out.length < spec.dataCodewords) {
    out.push(padBytes[pi % 2] ?? 0xec)
    pi++
  }
  return out
}

export function generateQRMatrix(text: string): boolean[][] {
  const bytes = new TextEncoder().encode(text)
  const spec = VERSIONS.find((v) => bytes.length + 2 <= v.dataCodewords)
  if (!spec) {
    throw new Error('QR payload too long (max 134 bytes)')
  }

  const dataCw = encodeDataCodewords(bytes, spec)
  const blockDataLen = Math.floor(spec.dataCodewords / spec.blocks)
  const dataBlocks: number[][] = []
  const ecBlocks: number[][] = []
  for (let b = 0; b < spec.blocks; b++) {
    const slice = dataCw.slice(b * blockDataLen, (b + 1) * blockDataLen)
    dataBlocks.push(slice)
    ecBlocks.push(rsRemainder(slice, spec.ecPerBlock))
  }

  const finalCw: number[] = []
  for (let i = 0; i < blockDataLen; i++) {
    for (let b = 0; b < spec.blocks; b++) finalCw.push(dataBlocks[b]?.[i] ?? 0)
  }
  for (let i = 0; i < spec.ecPerBlock; i++) {
    for (let b = 0; b < spec.blocks; b++) finalCw.push(ecBlocks[b]?.[i] ?? 0)
  }

  const size = spec.size
  const mat: boolean[][] = Array.from({ length: size }, () => new Array<boolean>(size).fill(false))
  const isFunc: boolean[][] = Array.from({ length: size }, () => new Array<boolean>(size).fill(false))

  const setFunc = (r: number, c: number, dark: boolean) => {
    if (r < 0 || r >= size || c < 0 || c >= size) return
    const rowMat = mat[r]
    const rowFunc = isFunc[r]
    if (rowMat && rowFunc) {
      rowMat[c] = dark
      rowFunc[c] = true
    }
  }

  const drawFinder = (top: number, left: number) => {
    for (let r = -1; r <= 7; r++) {
      for (let c = -1; c <= 7; c++) {
        const rr = top + r
        const cc = left + c
        if (rr < 0 || rr >= size || cc < 0 || cc >= size) continue
        const inOuter = r >= 0 && r <= 6 && c >= 0 && c <= 6
        const border = r === 0 || r === 6 || c === 0 || c === 6
        const core = r >= 2 && r <= 4 && c >= 2 && c <= 4
        setFunc(rr, cc, inOuter && (border || core))
      }
    }
  }

  drawFinder(0, 0)
  drawFinder(0, size - 7)
  drawFinder(size - 7, 0)

  for (let i = 8; i < size - 8; i++) {
    setFunc(6, i, i % 2 === 0)
    setFunc(i, 6, i % 2 === 0)
  }

  for (const r of spec.alignCenters) {
    for (const c of spec.alignCenters) {
      if (isFunc[r]?.[c]) continue
      for (let dr = -2; dr <= 2; dr++) {
        for (let dc = -2; dc <= 2; dc++) {
          const dist = Math.max(Math.abs(dr), Math.abs(dc))
          setFunc(r + dr, c + dc, dist === 2 || dist === 0)
        }
      }
    }
  }

  // ECC Level L + Mask 0 => 15-bit BCH format word 0x77c4
  const formatWord = 0x77c4
  const getFmtBit = (i: number) => ((formatWord >> i) & 1) === 1

  setFunc(size - 8, 8, true)

  for (let i = 0; i <= 5; i++) setFunc(8, i, getFmtBit(14 - i))
  setFunc(8, 7, getFmtBit(8))
  setFunc(8, 8, getFmtBit(7))
  setFunc(7, 8, getFmtBit(6))
  for (let i = 0; i <= 5; i++) setFunc(5 - i, 8, getFmtBit(5 - i))

  for (let i = 0; i <= 6; i++) setFunc(size - 1 - i, 8, getFmtBit(14 - i))
  for (let i = 0; i <= 7; i++) setFunc(8, size - 8 + i, getFmtBit(7 - i))

  let bitIdx = 0
  const totalBits = finalCw.length * 8
  let upward = true
  for (let col = size - 1; col >= 1; col -= 2) {
    if (col === 6) col = 5
    for (let step = 0; step < size; step++) {
      const row = upward ? size - 1 - step : step
      const rowMat = mat[row]
      const rowFunc = isFunc[row]
      if (!rowMat || !rowFunc) continue
      for (const c of [col, col - 1]) {
        if (rowFunc[c]) continue
        let dark = false
        if (bitIdx < totalBits) {
          const byte = finalCw[bitIdx >> 3] ?? 0
          dark = ((byte >> (7 - (bitIdx & 7))) & 1) === 1
          bitIdx++
        }
        if ((row + c) % 2 === 0) dark = !dark
        rowMat[c] = dark
      }
    }
    upward = !upward
  }

  return mat
}

export function generateQRCodeSvgPath(text: string): { size: number; path: string } {
  const mat = generateQRMatrix(text)
  const n = mat.length
  const parts: string[] = []
  for (let r = 0; r < n; r++) {
    const row = mat[r]
    if (!row) continue
    for (let c = 0; c < n; c++) {
      if (row[c]) {
        parts.push(`M${c},${r}h1v1h-1z`)
      }
    }
  }
  return { size: n, path: parts.join('') }
}
