<template>
  <canvas ref="canvasRef" class="dither-canvas" aria-hidden="true" />
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'

const canvasRef = ref<HTMLCanvasElement | null>(null)

// 4x4 Bayer ordered dithering threshold matrix (0..15 normalized)
const BAYER_4X4 = [
  [0, 8, 2, 10],
  [12, 4, 14, 6],
  [3, 11, 1, 9],
  [15, 7, 13, 5]
]

// Cyanotype Pop palette: [R, G, B]
const PALETTE: [number, number, number][] = [
  [11, 29, 44],     // #0B1D2C Deep Navy
  [58, 149, 189],   // #3A95BD Cyanotype Mid
  [115, 195, 226],  // #73C3E2 Primary Sky
  [220, 241, 250]   // #DCF1FA Soft Ice
]

onMounted(() => {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  // Low internal resolution for crisp, authentic pixel dithering
  const w = 220
  const h = 140
  canvas.width = w
  canvas.height = h

  const imgData = ctx.createImageData(w, h)
  const data = imgData.data

  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      // Static layered cyanotype wave field
      const nx = x / w
      const ny = y / h
      const wave1 = Math.sin(nx * 5.5) * 0.22
      const wave2 = Math.cos(ny * 4.2) * 0.18
      const radial = Math.hypot(nx - 0.72, ny - 0.35)
      const base = 0.72 - radial * 0.65 + wave1 + wave2

      const clamped = Math.max(0, Math.min(0.999, base))
      const threshold = (BAYER_4X4[y & 3][x & 3] + 0.5) / 16

      // Map to 4-color cyanotype palette with Bayer dithering
      const scaled = clamped * (PALETTE.length - 1)
      const idxLow = Math.floor(scaled)
      const frac = scaled - idxLow
      const colorIdx = frac > threshold ? Math.min(PALETTE.length - 1, idxLow + 1) : idxLow
      const [r, g, b] = PALETTE[colorIdx]

      const offset = (y * w + x) * 4
      data[offset] = r
      data[offset + 1] = g
      data[offset + 2] = b
      data[offset + 3] = 255
    }
  }
  ctx.putImageData(imgData, 0, 0)
})
</script>

<style scoped>
.dither-canvas {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  image-rendering: pixelated;
  image-rendering: crisp-edges;
  opacity: 0.92;
  pointer-events: none;
}
</style>
