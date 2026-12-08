// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build darwin && !ios && cgo

package rdp

import (
	"github.com/tailscale/yardparty/macdesk"
	"github.com/tailscale/yardparty/rdp"
)

func registerChildProc() {}

type platformState struct{}

func (*platformState) start(*extension) {}

func (*platformState) detach() func() { return nil }

func (*platformState) newDesktop(e *extension) (rdp.Desktop, error) {
	if screen, ax := macdesk.Permissions(); !screen || !ax {
		e.logf("macdesk permissions: Screen Recording=%v, Accessibility=%v", screen, ax)
	}
	return macdesk.New()
}
