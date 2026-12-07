// Go 构建入口：在 darwin 目标上应用 macOS 11 兼容补丁，并校验产物最低系统。
// 用法: node scripts/go-build.mjs [go build 参数...]  （包固定为仓库根目录）
import { spawnSync } from 'node:child_process'
import { existsSync, readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { DARWIN_MINIMUM, formatVersion, minimumOSSummary, prepareOverlay, referencesMacOS12Symbol, withMinimumOS } from './go-macos11.mjs'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const args = process.argv.slice(2)

function goEnv(name) {
  const result = spawnSync('go', ['env', name], { cwd: root, encoding: 'utf8' })
  if (result.status !== 0) throw new Error(`go env ${name} 失败: ${result.stderr || result.stdout}`)
  return result.stdout.trim()
}

function outputPath(goos) {
  for (let i = 0; i < args.length; i++) {
    if (args[i] === '-o') return path.resolve(args[i + 1])
    if (args[i].startsWith('-o=')) return path.resolve(args[i].slice(3))
  }
  return path.join(root, 'farm' + (goos === 'windows' ? '.exe' : ''))
}

const goos = process.env.GOOS || goEnv('GOOS')
const output = outputPath(goos)
const command = ['build', ...args, '.']
if (goos === 'darwin') {
  const overlay = prepareOverlay()
  command.splice(1, 0, '-overlay', overlay)
  console.log(`[构建] macOS 11 兼容标准库补丁: ${overlay}`)
}
const result = spawnSync('go', command, { cwd: root, stdio: 'inherit' })
if (result.error) throw result.error
if (result.status !== 0) process.exit(result.status ?? 1)

if (goos === 'darwin') {
  if (!existsSync(output)) throw new Error(`未找到构建产物: ${output}`)
  const buffer = readFileSync(output)
  if (referencesMacOS12Symbol(buffer)) throw new Error(`产物仍引用 macOS 12 符号 ${'SecTrustCopyCertificateChain'}: ${output}`)
  writeFileSync(output, withMinimumOS(buffer, DARWIN_MINIMUM))
  const summary = minimumOSSummary(readFileSync(output))
  console.log(`[构建] ${path.relative(root, output)} minOS ${summary?.minOS}（声明 ${formatVersion(DARWIN_MINIMUM)}）`)
}
