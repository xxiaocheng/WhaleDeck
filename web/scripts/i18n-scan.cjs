#!/usr/bin/env node
const fs = require('fs')
const path = require('path')

const root = path.resolve(__dirname, '..')
const SRC_DIR = path.join(root, 'src')
const OUTPUT = path.join(root, 'i18n-report.json')

const cjkRegex = /[\u3400-\u9FBF\uF900-\uFAFF]/
const exts = new Set(['.vue', '.js', '.ts'])

/**
 * Recursively scan directory and return file paths
 */
function walk(dir) {
  const entries = fs.readdirSync(dir, { withFileTypes: true })
  const files = []
  for (const e of entries) {
    if (e.name.startsWith('.')) continue
    const p = path.join(dir, e.name)
    if (e.isDirectory()) {
      files.push(...walk(p))
    } else if (exts.has(path.extname(p))) {
      files.push(p)
    }
  }
  return files
}

function scanFile(file) {
  const content = fs.readFileSync(file, 'utf8')
  const lines = content.split(/\r?\n/)
  const hits = []
  lines.forEach((line, idx) => {
    if (cjkRegex.test(line)) {
      // Heuristics: ignore comments-only lines
      const trim = line.trim()
      if (trim.startsWith('//') || trim.startsWith('/*') || trim.startsWith('*')) return
      // Ignore Element Plus CSS vars etc.
      hits.push({ line: idx + 1, text: line.trim().slice(0, 200) })
    }
  })
  return hits
}

function main() {
  const files = walk(SRC_DIR)
  const report = {}
  for (const f of files) {
    const hits = scanFile(f)
    if (hits.length > 0) {
      report[path.relative(root, f)] = hits
    }
  }
  fs.writeFileSync(OUTPUT, JSON.stringify(report, null, 2), 'utf8')
  console.log(`i18n scan complete. Report -> ${OUTPUT}`)
}

main()


