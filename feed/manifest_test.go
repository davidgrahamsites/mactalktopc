package feed

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

func fixture(mac, pc []byte) Release {
	asset := func(name string, data []byte) Asset {
		sum := sha256.Sum256(data)
		return Asset{name, int64(len(data)), hex.EncodeToString(sum[:])}
	}
	return Release{"1.12.3", asset("Glidepair-mac-arm64.zip", mac), asset("Glidepair.exe", pc)}
}

func keyPair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func encode(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func signed(t *testing.T, key ed25519.PrivateKey, payload []byte) []byte {
	t.Helper()
	return encode(t, envelope{payload, ed25519.Sign(key, payload)})
}

func TestVerifyWireFormat(t *testing.T) {
	pub, key := keyPair(t)
	r := fixture([]byte("m"), []byte("w"))
	payload := encode(t, r)
	expected := "{\"Version\":\"1.12.3\",\"Mac\":{\"Name\":\"Glidepair-mac-arm64.zip\",\"Size\":1,\"SHA256\":\"" + r.Mac.SHA256 + "\"},\"Windows\":{\"Name\":\"Glidepair.exe\",\"Size\":1,\"SHA256\":\"" + r.Windows.SHA256 + "\"}}"
	if string(payload) != expected {
		t.Fatal("the signed JSON schema changed")
	}
	data := signed(t, key, payload)
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, data, "", "  "); err != nil {
		t.Fatal(err)
	}
	for _, raw := range [][]byte{data, append(pretty.Bytes(), '\n')} {
		got, err := Verify(raw, pub)
		if err != nil || got != r {
			t.Fatal("valid signature rejected", err)
		}
	}
}

func TestVerifyRejectsForgery(t *testing.T) {
	pub, key := keyPair(t)
	other, _ := keyPair(t)
	payload := encode(t, fixture([]byte("m"), []byte("w")))
	data := signed(t, key, payload)
	for _, wrong := range []ed25519.PublicKey{nil, {}, pub[:31], append(bytes.Clone(pub), 0), other} {
		if r, err := Verify(data, wrong); err == nil || r != (Release{}) {
			t.Fatal("wrong key accepted")
		}
	}
	sig := ed25519.Sign(key, payload)
	replaced := bytes.Replace(payload, []byte("1.12.3"), []byte("9.99.9"), 1)
	for _, bad := range [][]byte{
		nil, {}, []byte("{}"), []byte("null"), []byte("malformed"), append(bytes.Clone(data), data...), append(bytes.Clone(data), bytes.Repeat([]byte(" "), maxManifest)...),
		encode(t, envelope{payload, nil}), encode(t, envelope{payload, sig[:63]}), encode(t, envelope{replaced, sig}),
		bytes.Replace(data, []byte("Signature"), []byte("signature"), 1),
		bytes.Replace(data, []byte("{"), []byte("{\"Payload\":null,"), 1),
		bytes.Replace(data, []byte("{"), []byte("{\"URL\":\"https://example.org\","), 1),
	} {
		if r, err := Verify(bad, pub); err == nil || r != (Release{}) {
			t.Fatal("accepted invalid envelope")
		}
	}
}

func TestRejectUnexpectedSignedPayload(t *testing.T) {
	pub, key := keyPair(t)
	base := fixture([]byte("mac"), []byte("pc"))
	raw := encode(t, base)
	reject := func(payload []byte) {
		t.Helper()
		if r, err := Verify(signed(t, key, payload), pub); err == nil || r != (Release{}) {
			t.Fatal("unexpected payload accepted")
		}
	}
	reject([]byte("not JSON"))
	reject([]byte("{}"))
	reject(append(bytes.Clone(raw), '\n'))
	reject(bytes.Replace(raw, []byte("Version"), []byte("version"), 1))
	reject(bytes.Replace(raw, []byte("{"), []byte("{\"Version\":\"0.1.0\","), 1))
	reject(bytes.Replace(raw, []byte("Name"), []byte("URL\":\"https://example.org\",\"Name"), 1))
	for _, change := range []func(*Release){
		func(r *Release) { r.Version = "01.2.3" },
		func(r *Release) { r.Mac.Name = "../Glidepair-mac-arm64.zip" },
		func(r *Release) { r.Windows.Name = "Glidepair.EXE" },
		func(r *Release) { r.Mac, r.Windows = r.Windows, r.Mac },
		func(r *Release) { r.Mac.SHA256 = strings.ToUpper(r.Mac.SHA256) },
		func(r *Release) { r.Windows.SHA256 = strings.Repeat("g", 64) },
		func(r *Release) { r.Mac.SHA256 = r.Mac.SHA256[:63] },
		func(r *Release) { r.Windows.SHA256 = "" },
		func(r *Release) { r.Windows.Size = 0 },
		func(r *Release) { r.Mac.Size = -1 },
		func(r *Release) { r.Mac.Size = 128<<20 + 1 },
		func(r *Release) { r.Windows.Size = 64<<20 + 1 },
	} {
		r := base
		change(&r)
		reject(encode(t, r))
	}
	base.Mac.Size = 128 << 20
	base.Windows.Size = 64 << 20
	if _, err := Verify(signed(t, key, encode(t, base)), pub); err != nil {
		t.Fatal("size limits should be inclusive", err)
	}
}

func TestNewer(t *testing.T) {
	for _, v := range [][2]string{{"0.0.1", "0.0.0"}, {"0.4.10", "0.4.9"}, {"0.10.1", "0.9.99"}, {"10.0.0", "9.99.99"}} {
		if !Newer(v[0], v[1]) || Newer(v[1], v[0]) || Newer(v[0], v[0]) {
			t.Fatal("bad ordering", v)
		}
	}
	for _, v := range []string{"", "1", "1.0", "1..2", "0.0.1.2", "0.0.1+dev", "v1.2.3", "-1.2.3", "1.2.03", "1.02.3", "01.2.3", "1.2.3 ", "1.2.3\n", "١.2.3", "+1.2.3", "1.2.18446744073709551616", "1.2.0/../bad"} {
		if Newer(v, "0.0.0") || Newer("999.0.0", v) {
			t.Fatalf("accepted invalid version %q", v)
		}
	}
}
