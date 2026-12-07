// 校验发布产物确实能在声明的最低系统（macOS 11）上运行。
// 用法: node scripts/verification/macos-min-system.mjs <产物路径...>
//   - 二进制：LC_BUILD_VERSION 的 minos 不得高于 11.0，且不得引用 macOS 12 专属符号；
//   - .app：额外校验 Info.plist 的 LSMinimumSystemVersion 与之一致，并检查包内 farm / farm-gui。
import assert from 'node:assert/strict'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { spawnSync } from 'node:child_process'
import path from 'node:path'
import { DARWIN_MINIMUM, formatVersion, minimumOSSummary, referencesMacOS12Symbol } from '../go-macos11.mjs'

const inputs = process.argv.slice(2)
assert(inputs.length > 0, '用法: macos-min-system.mjs <产物路径...>')
const expected = formatVersion(DARWIN_MINIMUM)

function parseVersion(value) {
  const parts = value.split('.').map(Number)
  return { major: parts[0] ?? 0, minor: parts[1] ?? 0, patch: parts[2] ?? 0 }
}

function compare(a, b) {
  for (const key of ['major', 'minor', 'patch']) if (a[key] !== b[key]) return a[key] - b[key]
  return 0
}

function findApps(directory) {
  return readdirSync(directory, { withFileTypes: true }).flatMap(item => {
    const full = path.join(directory, item.name)
    if (!item.isDirectory()) return []
    if (item.name.endsWith('.app')) return [full]
    return findApps(full)
  })
}

function verifyBinary(file) {
  const summary = minimumOSSummary(readFileSync(file))
  assert(summary, `${file} 不是带 LC_BUILD_VERSION 的 Mach-O`)
  assert(compare(parseVersion(summary.minOS), DARWIN_MINIMUM) <= 0, `${file} minos=${summary.minOS} 高于声明的 ${expected}`)
  assert(!referencesMacOS12Symbol(readFileSync(file)), `${file} 仍引用 macOS 12 专属符号 SecTrustCopyCertificateChain`)
  return `${path.basename(file)} minos=${summary.minOS}`
}

function plistMinimumSystemVersion(app) {
  const result = spawnSync('plutil', ['-extract', 'LSMinimumSystemVersion', 'raw', '-o', '-', path.join(app, 'Contents', 'Info.plist')], { encoding: 'utf8' })
  assert.equal(result.status, 0, `读取 ${app} 的 LSMinimumSystemVersion 失败: ${result.stderr || result.stdout}`)
  return result.stdout.trim()
}

function verifyApp(app) {
  const declared = plistMinimumSystemVersion(app)
  assert.equal(declared, expected, `${app} LSMinimumSystemVersion=${declared} 与构建目标 ${expected} 不一致`)
  const binaries = ['farm', 'farm-gui'].map(name => path.join(app, 'Contents', 'MacOS', name))
  for (const binary of binaries) {
    assert(statSync(binary, { throwIfNoEntry: false })?.isFile(), `缺少可执行文件: ${binary}`)
  }
  return [`${path.basename(app)} LSMinimumSystemVersion=${declared}`, ...binaries.map(verifyBinary)]
}

const apps = []
const binaries = []
for (const input of inputs) {
  const stat = statSync(input, { throwIfNoEntry: false })
  assert(stat, `路径不存在: ${input}`)
  if (stat.isDirectory()) apps.push(...findApps(input))
  else if (input.endsWith('.app')) apps.push(input)
  else binaries.push(input)
}
assert(apps.length + binaries.length > 0, '未找到可校验的 .app 或二进制')

const report = [...apps.flatMap(verifyApp), ...binaries.map(verifyBinary)]
console.log(report.join('\n'))
console.log(`PASS: 产物最低系统不高于 macOS ${expected}，且未引用 macOS 12 专属符号`)
