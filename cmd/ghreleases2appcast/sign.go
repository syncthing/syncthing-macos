package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var plistPublicEdKey = regexp.MustCompile(`<key>SUPublicEDKey</key>\s*<string>([^<]*)</string>`)

// sparkleSign returns the value for sparkle:edSignature. privateKey is the
// base64 seed written by Sparkle's `generate_keys -x`. It must belong to
// publicKey (SUPublicEDKey): an app rejects an update that its own key cannot verify.
func sparkleSign(data []byte, privateKey, publicKey string) (string, error) {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privateKey))
	if err != nil {
		return "", fmt.Errorf("decode private key: %w", err)
	}
	if len(seed) != ed25519.SeedSize {
		return "", fmt.Errorf("private key must decode to a %d byte seed (generate_keys -x), got %d bytes", ed25519.SeedSize, len(seed))
	}
	key := ed25519.NewKeyFromSeed(seed)
	if got := base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)); got != publicKey {
		return "", fmt.Errorf("private key belongs to public key %s, but SUPublicEDKey is %q", got, publicKey)
	}
	return base64.StdEncoding.EncodeToString(ed25519.Sign(key, data)), nil
}

// printSignature prints the EdDSA signature of file, signed with the key in
// $SPARKLE_ED_PRIVATE_KEY and checked against SUPublicEDKey in plistPath.
func printSignature(file, plistPath string) error {
	plist, err := os.ReadFile(plistPath)
	if err != nil {
		return err
	}
	m := plistPublicEdKey.FindSubmatch(plist)
	if m == nil {
		return fmt.Errorf("no SUPublicEDKey in %s", plistPath)
	}
	privateKey := os.Getenv("SPARKLE_ED_PRIVATE_KEY")
	if privateKey == "" {
		return fmt.Errorf("SPARKLE_ED_PRIVATE_KEY is not set")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	sig, err := sparkleSign(data, privateKey, string(m[1]))
	if err != nil {
		return err
	}
	fmt.Println(sig)
	return nil
}
