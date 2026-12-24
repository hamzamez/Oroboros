package stdlib

import "strings"

// The hand declarations of Go's crypto packages (golib-crypto-2026-12-22): the reasons their names are exempt from the survey, for the
// rows of tooling_test.go and for the packages new here.

const (
	aFieldRead = "a field read, the struct's projection; the survey generates its literal, not its projections"
	aFieldSet  = "a field's write, x.F = v; the survey generates no assignment"
	aLiteral   = "the struct's literal, or its address, at the fields a program gives; the survey's new takes every field, or answers the value"
	aConverted = "a conversion between a host type and what the language holds it as; the survey generates none"
	anAnyParam = "a parameter or result of Go's any, which the survey does not generate; declared over go.Value, the host's empty interface (ADR 0045)"
	aVariable  = "a package VARIABLE; the survey generates functions, methods and constants"
	anUnshown  = "a reading of a host's nil pair, shown to no program: the declared name is made of it"
	aNumber    = "a constant of a named integer type, or a method of one, held as the integer it is"
)

// lacks is an exemption table: a reason and the names it is of, module.name each.
func lacks(pairs ...string) map[string]string {
	m := map[string]string{}
	for i := 0; i < len(pairs); i += 3 {
		for _, n := range strings.Fields(pairs[i+2]) {
			m[pairs[i+1]+"."+n] = pairs[i]
		}
	}
	return m
}

// whole adds modules the survey generates nothing in.
func whole(m map[string]string, why string, modules ...string) map[string]string {
	for _, n := range modules {
		m[n] = why
	}
	return m
}

func init() {
	handDeclared = append(handDeclared,
		handEntry{"go", "targets/go", "crypto/mldsa.oro", []string{"go/crypto/mldsa", "go/crypto/mldsa/Options", "go/crypto/mldsa/Parameters", "go/crypto/mldsa/PrivateKey", "go/crypto/mldsa/PublicKey"}, nil, false,
			lacks(aFieldRead, "go/crypto/mldsa/Options", "Context"), nil, nil},
		handEntry{"go", "targets/go", "crypto/dsa.oro", []string{"go/crypto/dsa", "go/crypto/dsa/Parameters", "go/crypto/dsa/PublicKey", "go/crypto/dsa/PrivateKey"}, nil, true,
			lacks(aVariable, "go/crypto/dsa", "ErrInvalidPublicKey",
				aNumber, "go/crypto/dsa", "L1024N160 L2048N224 L2048N256 L3072N256",
				aLiteral, "go/crypto/dsa/Parameters", "ref", aFieldRead, "go/crypto/dsa/Parameters", "P Q G",
				aLiteral, "go/crypto/dsa/PublicKey", "ref", aFieldRead, "go/crypto/dsa/PublicKey", "Parameters Y",
				aLiteral, "go/crypto/dsa/PrivateKey", "ref", aFieldRead, "go/crypto/dsa/PrivateKey", "PublicKey X"), nil, nil},
		handEntry{"go", "targets/go", "crypto/x509.oro", []string{"go/crypto/x509", "go/crypto/x509/CertPool", "go/crypto/x509/VerifyOptions", "go/crypto/x509/Certificate", "go/crypto/x509/CertificateRequest", "go/crypto/x509/RevocationList", "go/crypto/x509/RevocationListEntry", "go/crypto/x509/OID", "go/crypto/x509/PolicyMapping", "go/crypto/x509/ExtKeyUsage", "go/crypto/x509/KeyUsage", "go/crypto/x509/SignatureAlgorithm", "go/crypto/x509/PublicKeyAlgorithm", "go/crypto/x509/CertificateInvalidError", "go/crypto/x509/HostnameError", "go/crypto/x509/UnknownAuthorityError", "go/crypto/x509/SystemRootsError", "go/crypto/x509/InsecureAlgorithmError", "go/crypto/x509/ConstraintViolationError", "go/crypto/x509/UnhandledCriticalExtension"}, nil, true,
			lacks(aVariable, "go/crypto/x509", "IncorrectPasswordError ErrUnsupportedAlgorithm",
				aNumber, "go/crypto/x509", "KeyUsageDigitalSignature KeyUsageContentCommitment KeyUsageKeyEncipherment KeyUsageDataEncipherment KeyUsageKeyAgreement KeyUsageCertSign KeyUsageCRLSign KeyUsageEncipherOnly KeyUsageDecipherOnly ExtKeyUsageAny ExtKeyUsageServerAuth ExtKeyUsageClientAuth ExtKeyUsageCodeSigning ExtKeyUsageEmailProtection ExtKeyUsageIPSECEndSystem ExtKeyUsageIPSECTunnel ExtKeyUsageIPSECUser ExtKeyUsageTimeStamping ExtKeyUsageOCSPSigning ExtKeyUsageMicrosoftServerGatedCrypto ExtKeyUsageNetscapeServerGatedCrypto ExtKeyUsageMicrosoftCommercialCodeSigning ExtKeyUsageMicrosoftKernelCodeSigning UnknownPublicKeyAlgorithm RSA DSA ECDSA Ed25519 MLDSA UnknownSignatureAlgorithm MD2WithRSA MD5WithRSA SHA1WithRSA SHA256WithRSA SHA384WithRSA SHA512WithRSA DSAWithSHA1 DSAWithSHA256 ECDSAWithSHA1 ECDSAWithSHA256 ECDSAWithSHA384 ECDSAWithSHA512 SHA256WithRSAPSS SHA384WithRSAPSS SHA512WithRSAPSS PureEd25519 MLDSA44 MLDSA65 MLDSA87 NotAuthorizedToSign Expired CANotAuthorizedForThisName TooManyIntermediates IncompatibleUsage NameMismatch NameConstraintsWithoutSANs UnconstrainedName TooManyConstraints CANotAuthorizedForExtKeyUsage NoValidChains PEMCipherDES PEMCipher3DES PEMCipherAES128 PEMCipherAES192 PEMCipherAES256",
				aConverted, "go/crypto/x509", "extKeyUsageOf",
				"a callback the host keeps (ADR 0193): the survey generates no function-typed parameter", "go/crypto/x509/CertPool", "AddCertWithConstraint",
				anAnyParam, "go/crypto/x509", "ParsePKCS8PrivateKey MarshalPKCS8PrivateKey ParsePKIXPublicKey MarshalPKIXPublicKey CreateCertificate CreateCertificateRequest",
				aLiteral, "go/crypto/x509/Certificate", "ref",
				anAnyParam, "go/crypto/x509/Certificate", "CreateCRL",
				aFieldRead, "go/crypto/x509/Certificate", "UnhandledCriticalExtensions UnknownExtKeyUsage PolicyIdentifiers IPAddresses PermittedIPRanges ExcludedIPRanges Raw RawTBSCertificate RawSubjectPublicKeyInfo RawSubject RawIssuer RawSignatureAlgorithm Signature PublicKey Version SerialNumber Issuer Extensions PublicKeyAlgorithm SignatureAlgorithm KeyUsage Subject NotBefore NotAfter ExtraExtensions ExtKeyUsage BasicConstraintsValid IsCA MaxPathLen MaxPathLenZero SubjectKeyId AuthorityKeyId OCSPServer IssuingCertificateURL DNSNames EmailAddresses URIs PermittedDNSDomainsCritical PermittedDNSDomains ExcludedDNSDomains PermittedEmailAddresses ExcludedEmailAddresses PermittedURIDomains ExcludedURIDomains CRLDistributionPoints Policies InhibitAnyPolicy InhibitAnyPolicyZero InhibitPolicyMapping InhibitPolicyMappingZero RequireExplicitPolicy RequireExplicitPolicyZero PolicyMappings",
				aFieldSet, "go/crypto/x509/Certificate", "setUnhandledCriticalExtensions setUnknownExtKeyUsage setPolicyIdentifiers setIPAddresses setPermittedIPRanges setExcludedIPRanges setSignatureAlgorithm setKeyUsage setSubject setNotBefore setNotAfter setExtraExtensions setExtKeyUsage setBasicConstraintsValid setIsCA setMaxPathLen setMaxPathLenZero setSubjectKeyId setAuthorityKeyId setOCSPServer setIssuingCertificateURL setDNSNames setEmailAddresses setURIs setPermittedDNSDomainsCritical setPermittedDNSDomains setExcludedDNSDomains setPermittedEmailAddresses setExcludedEmailAddresses setPermittedURIDomains setExcludedURIDomains setCRLDistributionPoints setPolicies setInhibitAnyPolicy setInhibitAnyPolicyZero setInhibitPolicyMapping setInhibitPolicyMappingZero setRequireExplicitPolicy setRequireExplicitPolicyZero setPolicyMappings",
				aLiteral, "go/crypto/x509/CertificateRequest", "ref",
				aFieldRead, "go/crypto/x509/CertificateRequest", "IPAddresses Raw RawTBSCertificateRequest RawSubjectPublicKeyInfo RawSubject RawSignatureAlgorithm Version Signature PublicKey Extensions PublicKeyAlgorithm SignatureAlgorithm Subject Attributes ExtraExtensions DNSNames EmailAddresses URIs",
				aFieldSet, "go/crypto/x509/CertificateRequest", "setIPAddresses setSignatureAlgorithm setSubject setAttributes setExtraExtensions setDNSNames setEmailAddresses setURIs",
				aLiteral, "go/crypto/x509/RevocationList", "ref",
				aFieldRead, "go/crypto/x509/RevocationList", "Number Raw RawTBSRevocationList RawIssuer RawSignatureAlgorithm Issuer AuthorityKeyId Signature ThisUpdate NextUpdate Extensions SignatureAlgorithm RevokedCertificateEntries RevokedCertificates ExtraExtensions",
				aFieldSet, "go/crypto/x509/RevocationList", "setSignatureAlgorithm setRevokedCertificateEntries setRevokedCertificates setExtraExtensions",
				aLiteral, "go/crypto/x509/RevocationListEntry", "of",
				aFieldRead, "go/crypto/x509/RevocationListEntry", "Raw SerialNumber RevocationTime ReasonCode Extensions ExtraExtensions",
				aFieldRead, "go/crypto/x509/PolicyMapping", "IssuerDomainPolicy SubjectDomainPolicy",
				aFieldRead, "go/crypto/x509/CertificateInvalidError", "Cert Reason Detail",
				aFieldRead, "go/crypto/x509/HostnameError", "Certificate Host",
				aFieldRead, "go/crypto/x509/UnknownAuthorityError", "Cert"), nil, nil},
		handEntry{"go", "targets/go", "crypto/x509/pkix.oro", []string{"go/crypto/x509/pkix/Name", "go/crypto/x509/pkix/RDNSequence", "go/crypto/x509/pkix/AttributeTypeAndValue", "go/crypto/x509/pkix/AttributeTypeAndValueSET", "go/crypto/x509/pkix/Extension", "go/crypto/x509/pkix/AlgorithmIdentifier", "go/crypto/x509/pkix/RevokedCertificate", "go/crypto/x509/pkix/CertificateList", "go/crypto/x509/pkix/TBSCertificateList"}, nil, true,
			lacks(aConverted, "go/crypto/x509/pkix/Name", "filled",
				aLiteral, "go/crypto/x509/pkix/Name", "of", aLiteral, "go/crypto/x509/pkix/AttributeTypeAndValue", "of",
				aLiteral, "go/crypto/x509/pkix/Extension", "of", aLiteral, "go/crypto/x509/pkix/AlgorithmIdentifier", "of",
				aFieldRead, "go/crypto/x509/pkix/Name", "CommonName Country ExtraNames Locality Names Organization OrganizationalUnit PostalCode Province SerialNumber StreetAddress",
				aConverted, "go/crypto/x509/pkix/RDNSequence", "sets",
				aFieldRead, "go/crypto/x509/pkix/AttributeTypeAndValue", "Type Value",
				aFieldRead, "go/crypto/x509/pkix/AttributeTypeAndValueSET", "Type Value",
				aFieldRead, "go/crypto/x509/pkix/Extension", "Id Critical Value",
				aFieldRead, "go/crypto/x509/pkix/AlgorithmIdentifier", "Algorithm Parameters",
				aFieldRead, "go/crypto/x509/pkix/RevokedCertificate", "SerialNumber RevocationTime Extensions",
				aFieldRead, "go/crypto/x509/pkix/CertificateList", "SignatureValue TBSCertList SignatureAlgorithm",
				aFieldRead, "go/crypto/x509/pkix/TBSCertificateList", "Raw Version Signature Issuer ThisUpdate NextUpdate RevokedCertificates Extensions"), nil, nil},
		handEntry{"go", "targets/go", "crypto/hpke.oro", []string{"go/crypto/hpke", "go/crypto/hpke/Sender", "go/crypto/hpke/Recipient"}, nil, false, nil,
			[]string{"go/crypto/hpke/KEM", "go/crypto/hpke/KDF", "go/crypto/hpke/AEAD", "go/crypto/hpke/PublicKey", "go/crypto/hpke/PrivateKey"}, nil},
		handEntry{"go", "targets/go", "crypto/fips140.oro", []string{"go/crypto/fips140"}, nil, true,
			lacks("a callback during the call (ADR 0143): the survey generates no function-typed parameter", "go/crypto/fips140", "WithoutEnforcement"), nil, nil},
		handEntry{"go", "targets/go", "crypto/tls.oro", []string{"go/crypto/tls", "go/crypto/tls/Dialer", "go/crypto/tls/Config", "go/crypto/tls/Conn", "go/crypto/tls/ConnectionState", "go/crypto/tls/Certificate", "go/crypto/tls/CipherSuite", "go/crypto/tls/ClientSessionState", "go/crypto/tls/SessionState", "go/crypto/tls/ClientHelloInfo", "go/crypto/tls/CertificateRequestInfo", "go/crypto/tls/EncryptedClientHelloKey", "go/crypto/tls/AlertError", "go/crypto/tls/CertificateVerificationError", "go/crypto/tls/ECHRejectionError", "go/crypto/tls/RecordHeaderError", "go/crypto/tls/QUICConfig", "go/crypto/tls/QUICConn", "go/crypto/tls/QUICSessionTicketOptions", "go/crypto/tls/QUICEvent"}, nil, true,
			lacks(aNumber, "go/crypto/tls", "VersionSSL30 NoClientCert RequestClientCert RequireAnyClientCert VerifyClientCertIfGiven RequireAndVerifyClientCert RenegotiateNever RenegotiateOnceAsClient RenegotiateFreelyAsClient CurveP256 CurveP384 CurveP521 X25519 X25519MLKEM768 SecP256r1MLKEM768 SecP384r1MLKEM1024 MLKEM1024 PKCS1WithSHA256 PKCS1WithSHA384 PKCS1WithSHA512 PSSWithSHA256 PSSWithSHA384 PSSWithSHA512 ECDSAWithP256AndSHA256 ECDSAWithP384AndSHA384 ECDSAWithP521AndSHA512 Ed25519 MLDSA44 MLDSA65 MLDSA87 PKCS1WithSHA1 ECDSAWithSHA1 QUICEncryptionLevelInitial QUICEncryptionLevelEarly QUICEncryptionLevelHandshake QUICEncryptionLevelApplication QUICNoEvent QUICSetReadSecret QUICSetWriteSecret QUICWriteData QUICTransportParameters QUICTransportParametersRequired QUICRejectedEarlyData QUICHandshakeDone QUICResumeSession QUICStoreSession QUICErrorEvent",
				aConverted, "go/crypto/tls", "curveIDOf signatureSchemeOf",
				anUnshown, "go/crypto/tls/Config", "opened absent",
				aLiteral, "go/crypto/tls", "dialerOf",
				aLiteral, "go/crypto/tls/Config", "ref",
				aFieldRead, "go/crypto/tls/Config", "Certificates RootCAs ServerName NextProtos ClientAuth ClientCAs InsecureSkipVerify MinVersion MaxVersion CipherSuites PreferServerCipherSuites CurvePreferences SessionTicketsDisabled SessionTicketKey ClientSessionCache DynamicRecordSizingDisabled Renegotiation Rand KeyLogWriter EncryptedClientHelloConfigList EncryptedClientHelloKeys",
				"a callback the host keeps (ADR 0193): the survey generates no function-typed parameter", "go/crypto/tls/Config", "setGetCertificate setGetClientCertificate setGetConfigForClient setGetEncryptedClientHelloKeys setWrapSession setVerifyPeerCertificate setVerifyConnection setEncryptedClientHelloRejectionVerify setTime",
				aFieldSet, "go/crypto/tls/Config", "setCertificates setRootCAs setServerName setNextProtos setClientAuth setClientCAs setInsecureSkipVerify setMinVersion setMaxVersion setCipherSuites setPreferServerCipherSuites setCurvePreferences setSessionTicketsDisabled setSessionTicketKey setClientSessionCache setDynamicRecordSizingDisabled setRenegotiation setRand setKeyLogWriter setEncryptedClientHelloConfigList setEncryptedClientHelloKeys",
				aFieldRead, "go/crypto/tls/ConnectionState", "HandshakeComplete Version CipherSuite CurveID DidResume NegotiatedProtocol NegotiatedProtocolIsMutual ServerName PeerCertificates VerifiedChains SignedCertificateTimestamps OCSPResponse TLSUnique ECHAccepted HelloRetryRequest LocalCertificate",
				"Go's ExportKeyingMaterial, which is on a pointer, of a state by its value", "go/crypto/tls/ConnectionState", "keyingMaterial",
				aLiteral, "go/crypto/tls/ConnectionState", "ref",
				aLiteral, "go/crypto/tls/Certificate", "of ref",
				aFieldRead, "go/crypto/tls/Certificate", "Certificate PrivateKey SupportedSignatureAlgorithms OCSPStaple SignedCertificateTimestamps Leaf",
				aFieldRead, "go/crypto/tls/CipherSuite", "ID Name SupportedVersions Insecure",
				aFieldRead, "go/crypto/tls/SessionState", "Extra EarlyData",
				aFieldSet, "go/crypto/tls/SessionState", "setExtra setEarlyData",
				aLiteral, "go/crypto/tls/ClientHelloInfo", "of",
				aFieldRead, "go/crypto/tls/ClientHelloInfo", "CipherSuites ServerName SupportedCurves SupportedPoints SignatureSchemes SupportedProtos SupportedVersions Extensions HelloRetryRequest Conn",
				aFieldRead, "go/crypto/tls/CertificateRequestInfo", "AcceptableCAs SignatureSchemes Version",
				aFieldRead, "go/crypto/tls/EncryptedClientHelloKey", "Config PrivateKey SendAsRetry",
				aFieldRead, "go/crypto/tls/CertificateVerificationError", "UnverifiedCertificates Err",
				aFieldRead, "go/crypto/tls/ECHRejectionError", "RetryConfigList",
				aFieldRead, "go/crypto/tls/RecordHeaderError", "Msg RecordHeader Conn",
				aLiteral, "go/crypto/tls/QUICConfig", "ref",
				aFieldRead, "go/crypto/tls/QUICConfig", "TLSConfig EnableSessionEvents ClientHelloInfoConn",
				aFieldSet, "go/crypto/tls/QUICConfig", "setClientHelloInfoConn",
				aFieldRead, "go/crypto/tls/QUICEvent", "Kind Level Data Suite SessionState Err"),
			[]string{"go/crypto/tls/ClientSessionCache"}, nil},
	)
}
