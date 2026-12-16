// Purpose: Wrap new credential keys under a per-installation OS keyring identity.
// Pattern: HPKE and keyring adapter with transaction-scoped provisioning.
// Usage: Store.Set enables wrapping explicitly and Store.Get never provisions lost keys.
// Related: internal/storage/credentialkeys/store.go, internal/config/credentials/persistence.go.
package credentialkeys

import (
	"context"
	"crypto/hpke"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"os"

	"github.com/zalando/go-keyring"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

const ringService = "meca.hpke.v1"

func hasKeyring(ctx context.Context, db *sql.DB) (bool, error) {
	var present bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='keyring_owner')").Scan(&present)
	return present, err
}

func privateKey(account string) (hpke.PrivateKey, error) {
	if len(account) != 26 {
		return nil, fault.Errorf(diag.LocalKeysInvalidKey)
	}
	encoded, err := keyring.Get(ringService, account)
	if err != nil {
		return nil, fault.Errorf(diag.KeyringUnavailable)
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	defer clear(raw)
	if err != nil {
		return nil, fault.Errorf(diag.LocalKeysInvalidKey)
	}
	return hpke.MLKEM768X25519().NewPrivateKey(raw)
}

func storeWrapped(ctx context.Context, db *sql.DB, ref string, material []byte) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS keyring_owner(id INTEGER PRIMARY KEY CHECK(id=1),account TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS wrapped_keys(ref TEXT PRIMARY KEY,cipher BLOB NOT NULL) WITHOUT ROWID;`)
	if err != nil {
		return err
	}
	var account string
	err = tx.QueryRowContext(ctx, "SELECT account FROM keyring_owner WHERE id=1").Scan(&account)
	if errors.Is(err, sql.ErrNoRows) {
		// Never replace an existing OS identity. A failed commit can leave an unused entry.
		account = rand.Text()
		key, err := hpke.MLKEM768X25519().GenerateKey()
		if err != nil {
			return err
		}
		raw, err := key.Bytes()
		if err != nil {
			return err
		}
		defer clear(raw)
		if err = keyring.Set(ringService, account, base64.StdEncoding.EncodeToString(raw)); err != nil {
			return fault.Errorf(diag.KeyringWrite)
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO keyring_owner VALUES(1,?)", account); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	key, err := privateKey(account)
	if err != nil {
		return err
	}
	ciphertext, err := hpke.Seal(key.PublicKey(), hpke.HKDFSHA256(), hpke.AES256GCM(), []byte(ringService+ref), material)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO wrapped_keys(ref,cipher) SELECT ?,? WHERE NOT EXISTS(SELECT 1 FROM keys WHERE ref=?) ON CONFLICT(ref) DO NOTHING`, ref, ciphertext, ref)
	if err != nil {
		return err
	}
	var saved []byte
	if err = tx.QueryRowContext(ctx, "SELECT cipher FROM wrapped_keys WHERE ref=?", ref).Scan(&saved); err != nil {
		return err
	}
	opened, err := hpke.Open(key, hpke.HKDFSHA256(), hpke.AES256GCM(), []byte(ringService+ref), saved)
	defer clear(opened)
	if err != nil || subtle.ConstantTimeCompare(opened, material) != 1 {
		return fault.Errorf(diag.LocalKeysConflict)
	}
	return tx.Commit()
}

func readWrapped(ctx context.Context, db *sql.DB, ref string) ([]byte, error) {
	var account string
	var sealed []byte
	err := db.QueryRowContext(ctx, `SELECT account,cipher FROM keyring_owner,wrapped_keys WHERE id=1 AND ref=? AND length(cipher)<4096`, ref).Scan(&account, &sealed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, os.ErrNotExist
	}
	if err != nil {
		return nil, err
	}
	key, err := privateKey(account)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return hpke.Open(key, hpke.HKDFSHA256(), hpke.AES256GCM(), []byte(ringService+ref), sealed)
}
