package main

import (
	"unicode/utf16"

	"github.com/danieljoos/wincred"
)

// Le credenziali vivono nel Credential Manager di Windows come "utente@Wheris"
// (blob UTF-16 con BOM, lo stesso formato del keyring Python). Quelle salvate
// dalle versioni precedenti ("utente@DoveVM") vengono spostate al primo uso.

func credTarget(username string) string {
	return username + "@" + appName
}

func legacyCredTarget(username string) string {
	return username + "@" + legacyAppName
}

func encodeUTF16LE(s string) []byte {
	codes := utf16.Encode([]rune(s))
	buf := make([]byte, 0, len(codes)*2+2)
	buf = append(buf, 0xFF, 0xFE) // BOM, come password.encode('utf-16') in Python
	for _, c := range codes {
		buf = append(buf, byte(c), byte(c>>8))
	}
	return buf
}

func decodeUTF16LE(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		b = b[2:]
	}
	codes := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		codes = append(codes, uint16(b[i])|uint16(b[i+1])<<8)
	}
	return string(utf16.Decode(codes))
}

func SavePassword(username, password string) error {
	cred := wincred.NewGenericCredential(credTarget(username))
	cred.UserName = username
	cred.CredentialBlob = encodeUTF16LE(password)
	cred.Persist = wincred.PersistLocalMachine
	return cred.Write()
}

func GetPassword(username string) string {
	if cred, err := wincred.GetGenericCredential(credTarget(username)); err == nil && cred != nil {
		return decodeUTF16LE(cred.CredentialBlob)
	}
	// password salvata da Dove: la si sposta sul nome nuovo
	old, err := wincred.GetGenericCredential(legacyCredTarget(username))
	if err != nil || old == nil {
		return ""
	}
	pwd := decodeUTF16LE(old.CredentialBlob)
	if SavePassword(username, pwd) == nil {
		old.Delete()
	}
	return pwd
}

func DeletePassword(username string) {
	for _, target := range []string{credTarget(username), legacyCredTarget(username)} {
		if cred, err := wincred.GetGenericCredential(target); err == nil && cred != nil {
			cred.Delete()
		}
	}
}
