import { test } from 'node:test'
import assert from 'node:assert/strict'
import { DARWIN_MINIMUM, encodeVersion, formatVersion, minimumOSSummary, patchDarwinX509, readBuildVersion, referencesMacOS12Symbol, withMinimumOS } from './go-macos11.mjs'

const rootDarwin = `package x509

func (c *Certificate) systemVerify(opts *VerifyOptions) (chains [][]*Certificate, err error) {
	if ret, err := macOS.SecTrustEvaluateWithError(trustObj); err != nil {
		return nil, err
	}

	chainRef, err := macOS.SecTrustCopyCertificateChain(trustObj)
	if err != nil {
		return nil, err
	}
	defer macOS.CFRelease(chainRef)
	for i := 0; i < macOS.CFArrayGetCount(chainRef); i++ {
		certRef := macOS.CFArrayGetValueAtIndex(chainRef, i)
`

const securityGo = `package macos

//go:cgo_import_dynamic x509_SecTrustCopyCertificateChain SecTrustCopyCertificateChain "/System/Library/Frameworks/Security.framework/Versions/A/Security"

func SecTrustCopyCertificateChain(trustObj CFRef) (CFRef, error) {
	ret := syscall(abi.FuncPCABI0(x509_SecTrustCopyCertificateChain_trampoline), uintptr(trustObj), 0, 0, 0, 0, 0)
	if ret == 0 {
		return 0, OSStatus{"SecTrustCopyCertificateChain", int32(ret)}
	}
	return CFRef(ret), nil
}
func x509_SecTrustCopyCertificateChain_trampoline()

//go:cgo_import_dynamic x509_CFRelease CFRelease "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
`

const securityS = `TEXT ·x509_SecTrustEvaluateWithError_trampoline(SB),NOSPLIT,$0-0
	JMP x509_SecTrustEvaluateWithError(SB)
TEXT ·x509_SecTrustCopyCertificateChain_trampoline(SB),NOSPLIT,$0-0
	JMP x509_SecTrustCopyCertificateChain(SB)
TEXT ·x509_SecCertificateCopyData_trampoline(SB),NOSPLIT,$0-0
	JMP x509_SecCertificateCopyData(SB)
`

function machoWithBuildVersion(minOS, sdk) {
  const buffer = Buffer.alloc(56)
  buffer.writeUInt32LE(0xfeedfacf, 0)
  buffer.writeUInt32LE(0x01000007, 4) // CPU_TYPE_X86_64
  buffer.writeUInt32LE(2, 12) // MH_EXECUTE
  buffer.writeUInt32LE(1, 16) // ncmds
  buffer.writeUInt32LE(24, 20) // sizeofcmds
  buffer.writeUInt32LE(0x32, 32) // LC_BUILD_VERSION
  buffer.writeUInt32LE(24, 36) // cmdsize
  buffer.writeUInt32LE(1, 40) // PLATFORM_MACOS
  buffer.writeUInt32LE(encodeVersion(minOS), 44)
  buffer.writeUInt32LE(encodeVersion(sdk), 48)
  buffer.writeUInt32LE(0, 52) // ntools
  return buffer
}

test('patchDarwinX509 换回 macOS 11 可用的证书链 API', () => {
  const patched = patchDarwinX509({ rootDarwin, securityGo, securityS })
  assert.match(patched.rootDarwin, /SecTrustGetCertificateCount\(trustObj\)/)
  assert.match(patched.rootDarwin, /SecTrustGetCertificateAtIndex\(trustObj, i\)/)
  assert.doesNotMatch(patched.rootDarwin, /SecTrustCopyCertificateChain/)
  assert.match(patched.securityGo, /x509_SecTrustGetCertificateCount/)
  assert.match(patched.securityGo, /func SecTrustGetCertificateAtIndex\(/)
  assert.doesNotMatch(patched.securityGo, /SecTrustCopyCertificateChain/)
  assert.match(patched.securityS, /x509_SecTrustGetCertificateCount_trampoline/)
  assert.match(patched.securityS, /x509_SecTrustGetCertificateAtIndex_trampoline/)
  assert.doesNotMatch(patched.securityS, /SecTrustCopyCertificateChain/)
  // 原有其他符号与跳板保持不变
  assert.match(patched.securityGo, /x509_CFRelease/)
  assert.match(patched.securityS, /x509_SecCertificateCopyData_trampoline/)
})

test('patchDarwinX509 兼容 Go 1.25 的 macOS 与 Go 1.26 的 macos 包别名', () => {
  const go126 = rootDarwin.replaceAll('macOS.', 'macos.')
  const patched = patchDarwinX509({ rootDarwin: go126, securityGo, securityS })
  assert.match(patched.rootDarwin, /numCerts := macos\.SecTrustGetCertificateCount\(trustObj\)/)
  assert.match(patched.rootDarwin, /macos\.SecTrustGetCertificateAtIndex\(trustObj, i\)/)
  assert.doesNotMatch(patched.rootDarwin, /SecTrustCopyCertificateChain/)
})

test('patchDarwinX509 在标准库变化时失败而不是静默产出', () => {
  assert.throws(() => patchDarwinX509({ rootDarwin: rootDarwin.replace('SecTrustCopyCertificateChain', 'SecTrustCopyCertificateChainV2'), securityGo, securityS }), /root_darwin\.go/)
  assert.throws(() => patchDarwinX509({ rootDarwin, securityGo: securityGo.replace('x509_SecTrustCopyCertificateChain', 'x509_Other'), securityS }), /security\.go/)
  assert.throws(() => patchDarwinX509({ rootDarwin, securityGo, securityS: securityS.replace('x509_SecTrustCopyCertificateChain_trampoline', 'x509_Other') }), /security\.s/)
})

test('Mach-O minos 可读取并改写为 macOS 11', () => {
  const original = machoWithBuildVersion({ major: 12 }, { major: 12 })
  assert.deepEqual(readBuildVersion(original)?.minOS, { major: 12, minor: 0, patch: 0 })
  const patched = withMinimumOS(original)
  assert.equal(patched.length, original.length)
  assert.deepEqual(minimumOSSummary(patched), { kind: 'LC_BUILD_VERSION', minOS: '11.0', sdk: '12.0' })
  // 只改 minos 字段，其余字节不动
  for (let i = 0; i < original.length; i++) {
    if (i >= 44 && i < 48) continue
    assert.equal(patched[i], original[i], `byte ${i} 不应改变`)
  }
  assert.equal(formatVersion(DARWIN_MINIMUM), '11.0')
})

test('Mach-O 不支持时失败', () => {
  assert.equal(readBuildVersion(Buffer.alloc(64)), null)
  assert.throws(() => withMinimumOS(Buffer.alloc(64)), /Mach-O/)
})

test('识别 macOS 12 专属符号引用', () => {
  assert.equal(referencesMacOS12Symbol(Buffer.from('dyld: _SecTrustCopyCertificateChain')), true)
  assert.equal(referencesMacOS12Symbol(Buffer.from('SecTrustGetCertificateCount')), false)
})
