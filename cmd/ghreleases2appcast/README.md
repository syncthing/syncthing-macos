# ghreleases2appcast

This tool generates Sparkle appcast.xml file from the Github releases used
 in for the auto-updater builtin to the application bundle.

Build has been tested with go 1.11:

```
GO111MODULE=on go build .
``` 

## EdDSA signatures

Sparkle checks every update against the EdDSA public key `SUPublicEDKey` in the
installed app's `Info.plist`. The release workflow signs each DMG with
`go run . -sign <dmg>` and uploads the signature next to it as `<dmg>.edsig`;
this tool reads it into `sparkle:edSignature`. Signing fails, and nothing is
published, when the secret is missing or does not match `SUPublicEDKey`.

Once a release with `SUPublicEDKey` is out, every later release must be signed
with the same key, or its users get no more updates.

### Set up the key (once)

`generate_keys` ships in the Sparkle release archive under `bin/`, and after an
Xcode build in `DerivedData/syncthing-*/SourcePackages/artifacts/sparkle/Sparkle/bin/`.

```
generate_keys --account syncthing-macos           # stores the key in the login keychain, prints the public key
generate_keys --account syncthing-macos -x key.txt
gh secret set SPARKLE_ED_PRIVATE_KEY -R syncthing/syncthing-macos < key.txt
rm key.txt
```

Put the printed public key into `SUPublicEDKey` in both `syncthing/Info.plist`
and `syncthing/Info.plist.tmpl`. Keep a backup of the private key outside the
keychain: a lost key can only be replaced with a release that is also signed
with the same Developer ID.
