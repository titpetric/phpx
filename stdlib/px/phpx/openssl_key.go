//go:build phpx

package phpx

import (
	"crypto"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/pem"
	"hash"
	"math/big"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// The asymmetric half of the openssl extension the JWT and payment-gateway
// suites call: RSA key generation and loading, PEM export and details, raw
// RSA operations, and PKCS#1 v1.5 signing and verification. web-token's
// PS256/RSA-OAEP paths do their padding in PHP and call openssl_pkey_new with
// the raw key members and openssl_public_encrypt / openssl_private_decrypt
// with OPENSSL_NO_PADDING, which is the pair implemented here.

// OpenSSLKey holds a parsed RSA key pair; php passes the value between its
// openssl_* calls.
type OpenSSLKey struct {
	private *rsa.PrivateKey
	public  *rsa.PublicKey
}

func registerOpenSSLKey(rt *runner.Runtime) {
	for name, value := range map[string]int64{
		"OPENSSL_KEYTYPE_RSA": 0, "OPENSSL_KEYTYPE_DSA": 1, "OPENSSL_KEYTYPE_DH": 2,
		"OPENSSL_KEYTYPE_EC": 3, "OPENSSL_KEYTYPE_X25519": 4, "OPENSSL_KEYTYPE_ED25519": 5,
		"OPENSSL_KEYTYPE_X448": 6, "OPENSSL_KEYTYPE_ED448": 7,
		"OPENSSL_PKCS1_PADDING": 1, "OPENSSL_NO_PADDING": 3, "OPENSSL_PKCS1_OAEP_PADDING": 4,
		"OPENSSL_ALGO_SHA1": 1, "OPENSSL_ALGO_MD5": 2, "OPENSSL_ALGO_SHA256": 7,
		"OPENSSL_ALGO_SHA384": 8, "OPENSSL_ALGO_SHA512": 9,
	} {
		rt.SetConst(name, value)
	}
	rt.RegisterFunc("openssl_pkey_new", func(options any) any {
		opts, _ := options.(*model.Array)
		if opts != nil {
			if raw, ok := opts.Get("rsa"); ok {
				if key := opensslKeyFromMembers(raw); key != nil {
					return key
				}
			}
		}
		bits := int64(2048)
		if opts != nil {
			if v, ok := opts.Get("private_key_bits"); ok {
				bits = phpval.Int(v)
			}
			if v, ok := opts.Get("private_key_type"); ok {
				if phpval.Int(v) != 0 {
					return false
				}
			}
		}
		if bits < 512 || bits > 16384 {
			return false
		}
		priv, err := rsa.GenerateKey(rand.Reader, int(bits))
		if err != nil {
			return false
		}
		return &OpenSSLKey{private: priv, public: &priv.PublicKey}
	})
	rt.RegisterFunc("openssl_pkey_export", func(key any, out func(any), rest ...any) bool {
		k := opensslAsKey(key)
		if k == nil || k.private == nil || out == nil {
			return false
		}
		der, err := x509.MarshalPKCS8PrivateKey(k.private)
		if err != nil {
			return false
		}
		out(string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})))
		return true
	})
	rt.RegisterFunc("openssl_pkey_get_private", func(key any, _ ...any) any {
		if k := opensslAsKey(key); k != nil && k.private != nil {
			return k
		}
		s, ok := key.(string)
		if !ok {
			return false
		}
		if k := opensslParsePrivate(s); k != nil {
			return k
		}
		return false
	})
	rt.RegisterFunc("openssl_pkey_get_public", func(key any) any {
		if k := opensslAsKey(key); k != nil {
			return k
		}
		s, ok := key.(string)
		if !ok {
			return false
		}
		if k := opensslParsePublic(s); k != nil {
			return k
		}
		return false
	})
	rt.RegisterFunc("openssl_pkey_get_details", func(key any) any {
		k := opensslAsKey(key)
		if k == nil || k.public == nil {
			return false
		}
		return opensslKeyDetails(k)
	})
	rt.RegisterFunc("openssl_pkey_free", func(any) bool { return true })
	rt.RegisterFunc("openssl_free_key", func(any) bool { return true })
	rt.RegisterFunc("openssl_private_decrypt", func(data string, out func(any), key any, padding ...any) bool {
		k := opensslAsKey(key)
		if k == nil || k.private == nil || out == nil {
			return false
		}
		mode := int64(1)
		if len(padding) > 0 {
			mode = phpval.Int(padding[0])
		}
		var plain []byte
		var err error
		switch mode {
		case 3: // OPENSSL_NO_PADDING
			plain = opensslRawPrivate(k.private, []byte(data))
		case 1: // OPENSSL_PKCS1_PADDING
			plain, err = rsa.DecryptPKCS1v15(rand.Reader, k.private, []byte(data))
		default:
			return false
		}
		if err != nil {
			return false
		}
		out(string(plain))
		return true
	})
	rt.RegisterFunc("openssl_public_encrypt", func(data string, out func(any), key any, padding ...any) bool {
		k := opensslAsKey(key)
		if k == nil || k.public == nil || out == nil {
			return false
		}
		mode := int64(1)
		if len(padding) > 0 {
			mode = phpval.Int(padding[0])
		}
		var enc []byte
		var err error
		switch mode {
		case 3: // OPENSSL_NO_PADDING
			enc = opensslRawPublic(k.public, []byte(data))
		case 1: // OPENSSL_PKCS1_PADDING
			enc, err = rsa.EncryptPKCS1v15(rand.Reader, k.public, []byte(data))
		case 4: // OPENSSL_PKCS1_OAEP_PADDING
			enc, err = rsa.EncryptOAEP(sha1.New(), rand.Reader, k.public, []byte(data), nil)
		default:
			return false
		}
		if err != nil {
			return false
		}
		out(string(enc))
		return true
	})
	rt.RegisterFunc("openssl_sign", func(data string, sig func(any), key any, algo any) bool {
		k := opensslAsKey(key)
		if k == nil || k.private == nil || sig == nil {
			return false
		}
		h, ch, ok := opensslHash(algo)
		if !ok {
			return false
		}
		h.Write([]byte(data))
		out, err := rsa.SignPKCS1v15(rand.Reader, k.private, ch, h.Sum(nil))
		if err != nil {
			return false
		}
		sig(string(out))
		return true
	})
	rt.RegisterFunc("openssl_verify", func(data, signature string, key any, algo any) int64 {
		k := opensslAsKey(key)
		if k == nil || k.public == nil {
			return -1
		}
		h, ch, ok := opensslHash(algo)
		if !ok {
			return -1
		}
		h.Write([]byte(data))
		if err := rsa.VerifyPKCS1v15(k.public, ch, h.Sum(nil), []byte(signature)); err != nil {
			return 0
		}
		return 1
	})
}

// opensslKeyArg reads a key argument: an OpenSSLKey the script holds, or a
// PEM string php's openssl_* functions accept in its place.
func opensslKeyArg(v any) *OpenSSLKey {
	if k, ok := v.(*OpenSSLKey); ok {
		return k
	}
	if s, ok := v.(string); ok {
		if k := opensslParsePrivate(s); k != nil {
			return k
		}
		if k := opensslParsePublic(s); k != nil {
			return k
		}
	}
	return nil
}

func opensslAsKey(v any) *OpenSSLKey { return opensslKeyArg(v) }

func opensslParsePrivate(pemText string) *OpenSSLKey {
	rest := []byte(pemText)
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			return nil
		}
		switch block.Type {
		case "PRIVATE KEY":
			if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
				if rk, ok := key.(*rsa.PrivateKey); ok {
					return &OpenSSLKey{private: rk, public: &rk.PublicKey}
				}
			}
		case "RSA PRIVATE KEY":
			if rk, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
				return &OpenSSLKey{private: rk, public: &rk.PublicKey}
			}
		}
	}
}

func opensslParsePublic(pemText string) *OpenSSLKey {
	rest := []byte(pemText)
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			return nil
		}
		switch block.Type {
		case "PUBLIC KEY":
			if key, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
				if pub, ok := key.(*rsa.PublicKey); ok {
					return &OpenSSLKey{public: pub}
				}
			}
		case "RSA PUBLIC KEY":
			if pub, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
				return &OpenSSLKey{public: pub}
			}
		case "CERTIFICATE":
			if cert, err := x509.ParseCertificate(block.Bytes); err == nil {
				if pub, ok := cert.PublicKey.(*rsa.PublicKey); ok {
					return &OpenSSLKey{public: pub}
				}
			}
		case "PRIVATE KEY", "RSA PRIVATE KEY":
			if k := opensslParsePrivate(pemText); k != nil {
				return k
			}
		}
	}
}

func opensslKeyFromMembers(raw any) *OpenSSLKey {
	arr, ok := raw.(*model.Array)
	if !ok {
		return nil
	}
	member := func(name string) []byte {
		v, ok := arr.Get(name)
		if !ok || v == nil {
			return nil
		}
		return []byte(phpval.String(v))
	}
	n, e := member("n"), member("e")
	if len(n) == 0 || len(e) == 0 {
		return nil
	}
	pub := &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	privBytes := member("d")
	if len(privBytes) == 0 {
		return &OpenSSLKey{public: pub}
	}
	priv := &rsa.PrivateKey{PublicKey: *pub, D: new(big.Int).SetBytes(privBytes)}
	p, q := member("p"), member("q")
	if len(p) > 0 && len(q) > 0 {
		priv.Primes = []*big.Int{new(big.Int).SetBytes(p), new(big.Int).SetBytes(q)}
		priv.Precompute()
	}
	return &OpenSSLKey{private: priv, public: pub}
}

func opensslKeyDetails(k *OpenSSLKey) *model.Array {
	rsaArr := model.NewArray()
	rsaArr.Set("n", k.public.N.Bytes())
	e := big.NewInt(int64(k.public.E)).Bytes()
	rsaArr.Set("e", e)
	if k.private != nil {
		priv := k.private
		priv.Precompute()
		rsaArr.Set("d", priv.D.Bytes())
		if len(priv.Primes) >= 2 {
			p, q := priv.Primes[0], priv.Primes[1]
			rsaArr.Set("p", p.Bytes())
			rsaArr.Set("q", q.Bytes())
			rsaArr.Set("dmp1", priv.Precomputed.Dp.Bytes())
			rsaArr.Set("dmq1", priv.Precomputed.Dq.Bytes())
			rsaArr.Set("iqmp", priv.Precomputed.Qinv.Bytes())
		}
	}
	der, _ := x509.MarshalPKIXPublicKey(k.public)
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	out := model.NewArray()
	out.Set("bits", int64(k.public.N.BitLen()))
	out.Set("key", pubPEM)
	out.Set("type", int64(0))
	out.Set("rsa", rsaArr)
	return out
}

// opensslRawPublic applies RSA's public operation raw: m^e mod n, padded to
// the modulus length php returns with OPENSSL_NO_PADDING.
func opensslRawPublic(pub *rsa.PublicKey, in []byte) []byte {
	m := new(big.Int).SetBytes(in)
	c := new(big.Int).Exp(m, big.NewInt(int64(pub.E)), pub.N)
	return opensslPadLength(c.Bytes(), (pub.N.BitLen()+7)/8)
}

func opensslRawPrivate(priv *rsa.PrivateKey, in []byte) []byte {
	c := new(big.Int).SetBytes(in)
	m := new(big.Int).Exp(c, priv.D, priv.PublicKey.N)
	return opensslPadLength(m.Bytes(), (priv.PublicKey.N.BitLen()+7)/8)
}

func opensslPadLength(b []byte, size int) []byte {
	if len(b) >= size {
		return b[len(b)-size:]
	}
	out := make([]byte, size)
	copy(out[size-len(b):], b)
	return out
}

func opensslHash(algo any) (hash.Hash, crypto.Hash, bool) {
	name := ""
	switch v := algo.(type) {
	case int64:
		switch v {
		case 1:
			name = "sha1"
		case 2:
			name = "md5"
		case 7:
			name = "sha256"
		case 8:
			name = "sha384"
		case 9:
			name = "sha512"
		}
	case string:
		name = v
	}
	switch name {
	case "sha1":
		return sha1.New(), crypto.SHA1, true
	case "md5":
		return md5.New(), crypto.MD5, true
	case "sha256":
		return sha256.New(), crypto.SHA256, true
	case "sha384":
		return sha512.New384(), crypto.SHA384, true
	case "sha512":
		return sha512.New(), crypto.SHA512, true
	}
	return nil, 0, false
}
