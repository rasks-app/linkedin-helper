//go:build !darwin

// rasks-linkedin-helper - reads one person's LinkedIn inbox on their own Mac.
// Copyright (C) 2026 Rasks
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package main

import "errors"

const (
	defaultKeychainService = "Rasks LinkedIn"
	keychainAccount        = "session"
)

var (
	errNoSession          = errors.New("no LinkedIn session in the Keychain: sign in again")
	errKeychainUnsupported = errors.New("macOS Keychain is only available on darwin")
)

type keychainStore struct {
	service string
	account string
}

func (k keychainStore) Load() (Session, error) { return Session{}, errKeychainUnsupported }
func (k keychainStore) Save(Session) error     { return errKeychainUnsupported }
func (k keychainStore) Forget() error          { return errKeychainUnsupported }
