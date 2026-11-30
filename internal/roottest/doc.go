// Package roottest finds the module's root for a unit test that reads a
// file the module ships, such as config.json, from a test/ directory: a
// test names the files it reads, never a ../ path, and a file that isn't
// there fails the test.
//
// The package exports:
//
//   - [Dir]: the module's root, the directory of the go.mod nearest the
//     working directory, holding every file a test names
package roottest
