package model

import (
	"crypto/md5"

	"github.com/google/uuid"
)

// OfflinePlayerUUID derives the vanilla Minecraft offline-mode UUID for name:
// an RFC 4122 UUIDv3 over the raw MD5 digest of "OfflinePlayer:" + name with
// no namespace prefix. Case is preserved because offline-mode servers hash the
// exact username.
func OfflinePlayerUUID(name string) uuid.UUID {
	sum := md5.Sum([]byte("OfflinePlayer:" + name))
	var id uuid.UUID
	copy(id[:], sum[:])
	id[6] = (id[6] & 0x0f) | 0x30
	id[8] = (id[8] & 0x3f) | 0x80
	return id
}
