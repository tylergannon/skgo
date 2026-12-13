// Package toolchain defines the qualified toolchain for this skgo release:
// the Kit, Svelte and Go versions the module is built and tested against, the
// Node range, and the frontend tool environment. VitePlus is the primary
// frontend pin; PNPM is its qualified companion here, since upstream vp also
// allows project/environment package-manager selection.
//
// Every other place in the module that needs one of these values reads it
// from here, and the tests in this package pin each value to the file that
// actually enforces it (go.mod, the example application's package.json and
// lockfile), and the new-application README quotes them. These exported
// constants are also available to tools that consume release metadata.

package toolchain

// Kit is the @sveltejs/kit version skgo mirrors and patches.
const Kit = "3.5.2"

// Svelte is the svelte version the example application and new applications use.
const Svelte = "5.61.0"

// Go is the Go release the module declares and native development requires.
const Go = "1.27.5"

// Node is the range of Node releases the frontend tool environment accepts:
// the engines range the VitePlus release declares. It is narrower than Kit's
// own floor, so it is the range a developer must satisfy.
const Node = "^22.18.0 || ^24.11.0 || >=26.0.0"

// VitePlus is the minimum supported vp release and the example's frontend pin.
const VitePlus = "1.10.0"

// VitePlusCore is the managed Vite runtime package VitePlus 1.10.0 publishes.
// It has an independent version from the VitePlus executable.
const VitePlusCore = "8.4.2000"

// PNPM is the package manager vp resolves for this release.
const PNPM = "12.29.0"
