package store

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/zalando/go-keyring"
)

const service = "api-cupboard"

var (
	ErrBadName = errors.New("shelf name must use only a-z, 0-9 and -, and must not start with -")
	// A leading - would make the name look like a flag on the command line.
	validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
)

func ValidName(name string) bool { return validName.MatchString(name) }

func mapKeyringError(err error) error {
	if err == nil {
		return nil
	}
	message := strings.ToLower(err.Error())
	unavailable := strings.Contains(message, "org.freedesktop.dbus.error.serviceunknown") ||
		strings.Contains(message, "the name org.freedesktop.secrets was not provided") ||
		strings.Contains(message, "unable to get session bus") ||
		strings.Contains(message, "failed to connect to the session bus")
	if !unavailable {
		return err
	}
	return fmt.Errorf("no Secret Service found: start gnome-keyring or kwallet, see README: %w", err)
}

func SaveKey(shelf, key string) error {
	if !ValidName(shelf) {
		return ErrBadName
	}
	return mapKeyringError(keyring.Set(service, shelf, key))
}

func ReadKey(shelf string) (string, error) {
	if !ValidName(shelf) {
		return "", ErrBadName
	}
	key, err := keyring.Get(service, shelf)
	return key, mapKeyringError(err)
}

func DeleteKey(shelf string) error {
	if !ValidName(shelf) {
		return ErrBadName
	}
	return mapKeyringError(keyring.Delete(service, shelf))
}
