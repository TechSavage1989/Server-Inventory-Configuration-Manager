//go:build windows

package main

// signInFor is the vSphere sign-in for server as connect options, or false
// when none is held. Caller holds a.mu.
func (v *vmConnFields) signInFor(server string) (vmConnectOptions, bool) {
	c, ok := v.vsphereSignIn(server)
	if !ok {
		return vmConnectOptions{}, false
	}
	return vmConnectOptions{Server: c.server, User: c.account, Password: c.password, Thumbprint: c.thumbprint, UserAgent: displayName + " " + appVersion, AppVersion: appVersion}, true
}

// connectFor is the connect options for server: its vSphere sign-in when
// one is held, else the server name alone (a Hyper-V source, or a vSphere
// server whose password is no longer held).
func (v *vmConnFields) connectFor(server string) vmConnectOptions {
	if options, ok := v.signInFor(server); ok {
		return options
	}
	return vmConnectOptions{Server: server, UserAgent: displayName + " " + appVersion, AppVersion: appVersion}
}

// vsphereOptions is the vCenter or ESXi sign-in held, active or waiting,
// as connect options (empty when none is held). Consoles use it.
func (v *vmConnFields) vsphereOptions() vmConnectOptions {
	options, _ := v.signInFor("")
	return options
}

// vsphereOptionsForVM is the sign-in of the vCenter or ESXi tab whose
// inventory holds the VM (any number of tabs can be open, rule 101), else
// vsphereOptions.
func (v *vmConnFields) vsphereOptionsForVM(vmID string) vmConnectOptions {
	if inventory := v.inventoryHolding(vmID); inventory != nil {
		if options, ok := v.signInFor(inventory.Server); ok {
			return options
		}
	}
	return v.vsphereOptions()
}
