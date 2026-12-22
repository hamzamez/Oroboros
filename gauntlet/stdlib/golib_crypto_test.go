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
				aConverted, "go/crypto/x509", "ExtKeyUsageOf",
				anAnyParam, "go/crypto/x509", "ParsePKCS8PrivateKey MarshalPKCS8PrivateKey ParsePKIXPublicKey MarshalPKIXPublicKey CreateCertificate CreateCertificateRequest",
				aLiteral, "go/crypto/x509/Certificate", "ref",
				anAnyParam, "go/crypto/x509/Certificate", "CreateCRL",
				aFieldRead, "go/crypto/x509/Certificate", "Raw RawTBSCertificate RawSubjectPublicKeyInfo RawSubject RawIssuer RawSignatureAlgorithm Signature PublicKey Version SerialNumber Issuer Extensions PublicKeyAlgorithm SignatureAlgorithm KeyUsage Subject NotBefore NotAfter ExtraExtensions ExtKeyUsage BasicConstraintsValid IsCA MaxPathLen MaxPathLenZero SubjectKeyId AuthorityKeyId OCSPServer IssuingCertificateURL DNSNames EmailAddresses URIs PermittedDNSDomainsCritical PermittedDNSDomains ExcludedDNSDomains PermittedEmailAddresses ExcludedEmailAddresses PermittedURIDomains ExcludedURIDomains CRLDistributionPoints Policies InhibitAnyPolicy InhibitAnyPolicyZero InhibitPolicyMapping InhibitPolicyMappingZero RequireExplicitPolicy RequireExplicitPolicyZero PolicyMappings",
				aFieldSet, "go/crypto/x509/Certificate", "SetSignatureAlgorithm SetKeyUsage SetSubject SetNotBefore SetNotAfter SetExtraExtensions SetExtKeyUsage SetBasicConstraintsValid SetIsCA SetMaxPathLen SetMaxPathLenZero SetSubjectKeyId SetAuthorityKeyId SetOCSPServer SetIssuingCertificateURL SetDNSNames SetEmailAddresses SetURIs SetPermittedDNSDomainsCritical SetPermittedDNSDomains SetExcludedDNSDomains SetPermittedEmailAddresses SetExcludedEmailAddresses SetPermittedURIDomains SetExcludedURIDomains SetCRLDistributionPoints SetPolicies SetInhibitAnyPolicy SetInhibitAnyPolicyZero SetInhibitPolicyMapping SetInhibitPolicyMappingZero SetRequireExplicitPolicy SetRequireExplicitPolicyZero SetPolicyMappings",
				aLiteral, "go/crypto/x509/CertificateRequest", "ref",
				aFieldRead, "go/crypto/x509/CertificateRequest", "Raw RawTBSCertificateRequest RawSubjectPublicKeyInfo RawSubject RawSignatureAlgorithm Version Signature PublicKey Extensions PublicKeyAlgorithm SignatureAlgorithm Subject Attributes ExtraExtensions DNSNames EmailAddresses URIs",
				aFieldSet, "go/crypto/x509/CertificateRequest", "SetSignatureAlgorithm SetSubject SetAttributes SetExtraExtensions SetDNSNames SetEmailAddresses SetURIs",
				aLiteral, "go/crypto/x509/RevocationList", "ref",
				aFieldRead, "go/crypto/x509/RevocationList", "Number Raw RawTBSRevocationList RawIssuer RawSignatureAlgorithm Issuer AuthorityKeyId Signature ThisUpdate NextUpdate Extensions SignatureAlgorithm RevokedCertificateEntries RevokedCertificates ExtraExtensions",
				aFieldSet, "go/crypto/x509/RevocationList", "SetSignatureAlgorithm SetRevokedCertificateEntries SetRevokedCertificates SetExtraExtensions",
				aLiteral, "go/crypto/x509/RevocationListEntry", "of",
				aFieldRead, "go/crypto/x509/RevocationListEntry", "Raw SerialNumber RevocationTime ReasonCode Extensions ExtraExtensions",
				aFieldRead, "go/crypto/x509/PolicyMapping", "IssuerDomainPolicy SubjectDomainPolicy",
				aFieldRead, "go/crypto/x509/CertificateInvalidError", "Cert Reason Detail",
				aFieldRead, "go/crypto/x509/HostnameError", "Certificate Host",
				aFieldRead, "go/crypto/x509/UnknownAuthorityError", "Cert"), nil, nil},
		handEntry{"go", "targets/go", "crypto/x509/pkix.oro", []string{"go/crypto/x509/pkix/Name", "go/crypto/x509/pkix/RDNSequence", "go/crypto/x509/pkix/AttributeTypeAndValue", "go/crypto/x509/pkix/AttributeTypeAndValueSET", "go/crypto/x509/pkix/Extension", "go/crypto/x509/pkix/RevokedCertificate", "go/crypto/x509/pkix/CertificateList", "go/crypto/x509/pkix/TBSCertificateList"}, nil, true,
			lacks(aConverted, "go/crypto/x509/pkix/Name", "filled",
				aLiteral, "go/crypto/x509/pkix/Name", "of",
				aFieldRead, "go/crypto/x509/pkix/Name", "CommonName Country ExtraNames Locality Names Organization OrganizationalUnit PostalCode Province SerialNumber StreetAddress",
				aConverted, "go/crypto/x509/pkix/RDNSequence", "sets",
				aFieldRead, "go/crypto/x509/pkix/AttributeTypeAndValue", "Value",
				aFieldRead, "go/crypto/x509/pkix/AttributeTypeAndValueSET", "Value",
				aFieldRead, "go/crypto/x509/pkix/Extension", "Critical Value",
				aFieldRead, "go/crypto/x509/pkix/RevokedCertificate", "SerialNumber RevocationTime Extensions",
				aFieldRead, "go/crypto/x509/pkix/CertificateList", "TBSCertList SignatureAlgorithm",
				aFieldRead, "go/crypto/x509/pkix/TBSCertificateList", "Version Signature Issuer ThisUpdate NextUpdate RevokedCertificates Extensions"), nil, nil},
		handEntry{"go", "targets/go", "crypto/hpke.oro", []string{"go/crypto/hpke", "go/crypto/hpke/Sender", "go/crypto/hpke/Recipient"}, nil, false, nil,
			[]string{"go/crypto/hpke/KEM", "go/crypto/hpke/KDF", "go/crypto/hpke/AEAD", "go/crypto/hpke/PublicKey", "go/crypto/hpke/PrivateKey"}, nil},
		handEntry{"go", "targets/go", "crypto/fips140.oro", []string{"go/crypto/fips140"}, nil, true,
			lacks("a callback during the call (ADR 0143): the survey generates no function-typed parameter", "go/crypto/fips140", "WithoutEnforcement"), nil, nil},
	)
}
