// Package hsm will be the single place where the platform talks to HSMs and
// key managers over PKCS#11 and KMIP.
//
// Keeping these calls behind one interface lets the underlying libraries be
// replaced without changing the modules (see decision record 0001).
// It only reads key metadata. It must never export key material.
//
// Status: planned. See issues #8 and #14.
package hsm
