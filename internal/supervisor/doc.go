// Package supervisor is the P7 headless process supervisor behind the single
// ats-co-driver entry point (ADR-037).
//
// It owns the whole startup chain: preflight (single-instance lock, janitor of
// leftovers from an unclean exit, loopback port reservation), plugin sidecar,
// the first-run setup flow, the dashboard server, the live probe loop with
// backoff restarts, and the reverse-order graceful shutdown. The user-facing
// contract is one switch: starting the binary starts everything, closing it
// (Ctrl+C, closing the console window, quitting the terminal) stops everything.
//
// Everything except the thin cmd composition root depends on interfaces, so the
// whole state machine is unit-tested with fakes and the default test path never
// spawns a real child, never opens a browser and never needs the game.
package supervisor
