#!/usr/bin/env node
// Verifica que el bundle del frontend no supere el presupuesto definido (gzip).
// Uso: node scripts/check-bundle-size.mjs [distDir]
// Override del límite: BUNDLE_BUDGET_KB=350 node scripts/check-bundle-size.mjs

import { gzipSync } from 'node:zlib'
import { readdirSync, readFileSync } from 'node:fs'
import { join, relative } from 'node:path'

const DIST_DIR = process.argv[2] ?? 'apps/web/dist'
const BUDGET_KB = Number(process.env.BUNDLE_BUDGET_KB ?? 300)
const TRACKED_EXTENSIONS = new Set(['.js', '.css', '.html'])

if (!Number.isFinite(BUDGET_KB) || BUDGET_KB <= 0) {
  console.error(`BUNDLE_BUDGET_KB inválido: ${process.env.BUNDLE_BUDGET_KB}`)
  process.exit(2)
}

function collectedFiles(dir) {
  const entries = readdirSync(dir, { withFileTypes: true })
  const files = []
  for (const entry of entries) {
    const fullPath = join(dir, entry.name)
    if (entry.isDirectory()) {
      files.push(...collectedFiles(fullPath))
    } else if (TRACKED_EXTENSIONS.has(entry.name.slice(entry.name.lastIndexOf('.')))) {
      files.push(fullPath)
    }
  }
  return files
}

let files
try {
  files = collectedFiles(DIST_DIR)
} catch (error) {
  console.error(`No se pudo leer ${DIST_DIR}. Ejecutá el build del frontend primero.`)
  console.error(error instanceof Error ? error.message : String(error))
  process.exit(2)
}

if (files.length === 0) {
  console.error(`No se encontraron archivos .js/.css/.html en ${DIST_DIR}.`)
  process.exit(2)
}

const sizes = files.map((file) => {
  const gzipBytes = gzipSync(readFileSync(file)).length
  return { file: relative(DIST_DIR, file), gzipBytes }
})

const totalGzipBytes = sizes.reduce((total, item) => total + item.gzipBytes, 0)
const totalGzipKB = totalGzipBytes / 1024
const budgetBytes = BUDGET_KB * 1024

const formatter = new Intl.NumberFormat('es-ES', { maximumFractionDigits: 2 })

console.log('Archivos más pesados (gzip):')
for (const item of sizes.sort((a, b) => b.gzipBytes - a.gzipBytes).slice(0, 5)) {
  console.log(`  ${formatter.format(item.gzipBytes / 1024).padStart(8)} KB  ${item.file}`)
}
console.log(
  `Total gzip: ${formatter.format(totalGzipKB)} KB / presupuesto ${formatter.format(BUDGET_KB)} KB`,
)

if (totalGzipBytes > budgetBytes) {
  const excess = (totalGzipBytes - budgetBytes) / 1024
  console.error(
    `❌ El bundle supera el presupuesto por ${formatter.format(excess)} KB. ` +
      'Revisá las dependencias o el code splitting antes de mergear.',
  )
  process.exit(1)
}

const remaining = (budgetBytes - totalGzipBytes) / 1024
console.log(`✅ Bundle dentro del presupuesto (margen: ${formatter.format(remaining)} KB).`)
