// macOS 11 兼容构建支持。
//
// Go 1.25 起随包服务的最低系统升到 macOS 12，具体表现为：
//   1. 链接器给 darwin 可执行文件写死 LC_BUILD_VERSION minos=12.0；
//   2. crypto/x509 改用 macOS 12 才有的 SecTrustCopyCertificateChain，macOS 11 上 dyld 直接报
//      "Symbol not found: _SecTrustCopyCertificateChain" 并终止进程。
// 这里在构建期替换标准库的 darwin 证书链实现（回到 Go 1.24 的 SecTrustGetCertificateCount/
// SecTrustGetCertificateAtIndex），再把 Mach-O 的 minos 改写为 11.0，使 App 声明的最低系统与
// 实际可运行范围一致。标准库源文件与预期不一致时直接失败，避免静默生成不兼容产物。
import { spawnSync } from 'node:child_process'
import { mkdirSync, readFileSync, writeFileSync, existsSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
export const DARWIN_MINIMUM = { major: 11, minor: 0, patch: 0 }

const X509_ROOT = 'src/crypto/x509/root_darwin.go'
const X509_SECURITY_GO = 'src/crypto/x509/internal/macos/security.go'
const X509_SECURITY_S = 'src/crypto/x509/internal/macos/security.s'

const CHAIN_BLOCK = /chainRef, err := (macos|macOS)\.SecTrustCopyCertificateChain\(trustObj\)\n\tif err != nil \{\n\t\treturn nil, err\n\t\}\n\tdefer \1\.CFRelease\(chainRef\)\n\tfor i := 0; i < \1\.CFArrayGetCount\(chainRef\); i\+\+ \{\n\t\tcertRef := \1\.CFArrayGetValueAtIndex\(chainRef, i\)\n/
const CHAIN_REPLACEMENT = alias => `\tnumCerts := ${alias}.SecTrustGetCertificateCount(trustObj)
\tfor i := 0; i < numCerts; i++ {
\t\tcertRef, err := ${alias}.SecTrustGetCertificateAtIndex(trustObj, i)
`
const NEW_API_BLOCK = /\/\/go:cgo_import_dynamic x509_SecTrustCopyCertificateChain SecTrustCopyCertificateChain[^\n]*\n(?:.*\n)*?func x509_SecTrustCopyCertificateChain_trampoline\(\)\n/
const OLD_API_GO = `//go:cgo_import_dynamic x509_SecTrustGetCertificateCount SecTrustGetCertificateCount "/System/Library/Frameworks/Security.framework/Versions/A/Security"

func SecTrustGetCertificateCount(trustObj CFRef) int {
	ret := syscall(abi.FuncPCABI0(x509_SecTrustGetCertificateCount_trampoline), uintptr(trustObj), 0, 0, 0, 0, 0)
	return int(ret)
}
func x509_SecTrustGetCertificateCount_trampoline()

//go:cgo_import_dynamic x509_SecTrustGetCertificateAtIndex SecTrustGetCertificateAtIndex "/System/Library/Frameworks/Security.framework/Versions/A/Security"

func SecTrustGetCertificateAtIndex(trustObj CFRef, i int) (CFRef, error) {
	ret := syscall(abi.FuncPCABI0(x509_SecTrustGetCertificateAtIndex_trampoline), uintptr(trustObj), uintptr(i), 0, 0, 0, 0)
	if ret == 0 {
		return 0, OSStatus{"SecTrustGetCertificateAtIndex", int32(ret)}
	}
	return CFRef(ret), nil
}
func x509_SecTrustGetCertificateAtIndex_trampoline()

`
const NEW_ASM_BLOCK = /TEXT ·x509_SecTrustCopyCertificateChain_trampoline\(SB\),NOSPLIT,\$0-0\n\tJMP x509_SecTrustCopyCertificateChain\(SB\)\n/
const OLD_ASM = `TEXT ·x509_SecTrustGetCertificateCount_trampoline(SB),NOSPLIT,$0-0
	JMP x509_SecTrustGetCertificateCount(SB)
TEXT ·x509_SecTrustGetCertificateAtIndex_trampoline(SB),NOSPLIT,$0-0
	JMP x509_SecTrustGetCertificateAtIndex(SB)
`

// 把 darwin 证书链实现换回 macOS 11 可用的旧 API。返回替换后的源码。
export function patchDarwinX509({ rootDarwin, securityGo, securityS }) {
  const match = rootDarwin.match(CHAIN_BLOCK)
  if (!match) throw new Error(`Go 标准库与补丁预期不一致: ${X509_ROOT}`)
  const rootPatched = rootDarwin.replace(CHAIN_BLOCK, () => CHAIN_REPLACEMENT(match[1]))
  let goPatched = securityGo.replace(NEW_API_BLOCK, '')
  if (goPatched === securityGo) throw new Error(`Go 标准库与补丁预期不一致: ${X509_SECURITY_GO}`)
  goPatched += OLD_API_GO
  const sPatched = securityS.replace(NEW_ASM_BLOCK, OLD_ASM)
  if (sPatched === securityS) throw new Error(`Go 标准库与补丁预期不一致: ${X509_SECURITY_S}`)
  for (const [name, source] of [[X509_ROOT, rootPatched], [X509_SECURITY_GO, goPatched], [X509_SECURITY_S, sPatched]]) {
    if (source.includes('SecTrustCopyCertificateChain')) throw new Error(`补丁后仍引用 macOS 12 符号: ${name}`)
  }
  return { rootDarwin: rootPatched, securityGo: goPatched, securityS: sPatched }
}

function goEnv(name) {
  const result = spawnSync('go', ['env', name], { cwd: root, encoding: 'utf8' })
  if (result.status !== 0) throw new Error(`go env ${name} 失败: ${result.stderr || result.stdout}`)
  return result.stdout.trim()
}

// 生成 `go build -overlay` 配置，返回 overlay.json 路径。
export function prepareOverlay({ cacheDir = path.join(root, '.cache', 'go-macos11') } = {}) {
  const goroot = goEnv('GOROOT')
  const gomodcache = goEnv('GOMODCACHE')
  if (gomodcache && (goroot === gomodcache || goroot.startsWith(gomodcache + path.sep))) {
    throw new Error(`GOROOT 位于模块缓存（${goroot}），-overlay 不支持；请使用 setup-go 安装的 Go 或设置 GOTOOLCHAIN=local`)
  }
  const read = file => {
    const full = path.join(goroot, file)
    if (!existsSync(full)) throw new Error(`找不到 Go 标准库文件: ${full}`)
    return readFileSync(full, 'utf8')
  }
  const patched = patchDarwinX509({
    rootDarwin: read(X509_ROOT),
    securityGo: read(X509_SECURITY_GO),
    securityS: read(X509_SECURITY_S),
  })
  const version = goEnv('GOVERSION').replace(/[^\w.-]/g, '')
  const target = path.join(cacheDir, version)
  mkdirSync(target, { recursive: true })
  const replacements = {
    [path.join(goroot, X509_ROOT)]: 'root_darwin.go',
    [path.join(goroot, X509_SECURITY_GO)]: 'security.go',
    [path.join(goroot, X509_SECURITY_S)]: 'security.s',
  }
  const overlay = { Replace: {} }
  const contents = { 'root_darwin.go': patched.rootDarwin, 'security.go': patched.securityGo, 'security.s': patched.securityS }
  for (const [source, name] of Object.entries(replacements)) {
    const backing = path.join(target, name)
    writeFileSync(backing, contents[name])
    overlay.Replace[source] = backing
  }
  const overlayPath = path.join(target, 'overlay.json')
  writeFileSync(overlayPath, JSON.stringify(overlay, null, 2) + '\n')
  return overlayPath
}

const MH_MAGIC_64 = 0xfeedfacf
const MH_CIGAM_64 = 0xcffaedfe
const LC_VERSION_MIN_MACOSX = 0x24
const LC_BUILD_VERSION = 0x32
export const SECURITY_12_SYMBOL = 'SecTrustCopyCertificateChain'

export function encodeVersion({ major, minor = 0, patch = 0 }) {
  return ((major & 0xffff) << 16) | ((minor & 0xff) << 8) | (patch & 0xff)
}

export function decodeVersion(value) {
  return { major: (value >>> 16) & 0xffff, minor: (value >>> 8) & 0xff, patch: value & 0xff }
}

export function formatVersion({ major, minor, patch }) {
  return patch ? `${major}.${minor}.${patch}` : `${major}.${minor}`
}

// 解析 Mach-O 的 LC_BUILD_VERSION / LC_VERSION_MIN_MACOSX，返回偏移与版本。
export function readBuildVersion(buffer) {
  if (buffer.length < 32) return null
  const magic = buffer.readUInt32LE(0)
  if (magic === MH_CIGAM_64) return null
  if (magic !== MH_MAGIC_64) return null
  const ncmds = buffer.readUInt32LE(16)
  let offset = 32
  for (let i = 0; i < ncmds; i++) {
    if (offset + 8 > buffer.length) return null
    const command = buffer.readUInt32LE(offset)
    const size = buffer.readUInt32LE(offset + 4)
    if (size < 8) return null
    if (command === LC_BUILD_VERSION && offset + 20 <= buffer.length) {
      return { kind: 'LC_BUILD_VERSION', fieldOffset: offset + 12, minOS: decodeVersion(buffer.readUInt32LE(offset + 12)), sdk: decodeVersion(buffer.readUInt32LE(offset + 16)) }
    }
    if (command === LC_VERSION_MIN_MACOSX && offset + 16 <= buffer.length) {
      return { kind: 'LC_VERSION_MIN_MACOSX', fieldOffset: offset + 8, minOS: decodeVersion(buffer.readUInt32LE(offset + 8)), sdk: decodeVersion(buffer.readUInt32LE(offset + 12)) }
    }
    offset += size
  }
  return null
}

// 改写 minos（字节数不变），返回新 buffer。
export function withMinimumOS(buffer, version = DARWIN_MINIMUM) {
  const loaded = readBuildVersion(buffer)
  if (!loaded) throw new Error('未找到 Mach-O LC_BUILD_VERSION / LC_VERSION_MIN_MACOSX')
  const patched = Buffer.from(buffer)
  patched.writeUInt32LE(encodeVersion(version), loaded.fieldOffset)
  return patched
}

export function minimumOSSummary(buffer) {
  const loaded = readBuildVersion(buffer)
  if (!loaded) return null
  return { kind: loaded.kind, minOS: formatVersion(loaded.minOS), sdk: formatVersion(loaded.sdk) }
}

export function referencesMacOS12Symbol(buffer) {
  return buffer.includes(SECURITY_12_SYMBOL)
}

function main(argv) {
  const [command, ...rest] = argv
  if (command === 'overlay') {
    console.log(prepareOverlay())
    return
  }
  if (command === 'info') {
    const [file] = rest
    if (!file) throw new Error('用法: go-macos11.mjs info <file>')
    const summary = minimumOSSummary(readFileSync(file))
    console.log(JSON.stringify(summary, null, 2))
    return
  }
  if (command === 'minos') {
    const [file, value] = rest
    if (!file) throw new Error('用法: go-macos11.mjs minos <file> [版本]')
    const version = value ? { major: Number(value.split('.')[0]), minor: Number(value.split('.')[1] || 0), patch: 0 } : DARWIN_MINIMUM
    writeFileSync(file, withMinimumOS(readFileSync(file), version))
    console.log(`minos ${formatVersion(version)}: ${file}`)
    return
  }
  throw new Error(`未知命令: ${command ?? '(空)'}`)
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    main(process.argv.slice(2))
  } catch (error) {
    console.error(error.message)
    process.exit(1)
  }
}
