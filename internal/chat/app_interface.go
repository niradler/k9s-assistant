// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package chat

// K9sApp defines the minimal interface we need from k9s App
// We'll access the fields directly instead of through methods
type K9sApp interface {
	// Just need basic app functionality - we'll access Config field directly
}
