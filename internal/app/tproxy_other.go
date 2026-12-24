//go:build !linux

package app

import "fmt"

func tproxySupported() error                     { return fmt.Errorf("TProxy host management requires native Linux") }
func tproxyNetworks() ([]tproxyNetwork, []tproxyNetwork, error) { return nil, nil, tproxySupported() }
func tproxyClients(string) []tproxyClient        { return nil }
func tproxyValidateNetwork(TProxySettings) error { return tproxySupported() }
func tproxyListenerReady(int, ...int) bool               { return false }
func tproxyPreflight(TProxySettings) error       { return tproxySupported() }
func tproxyActivate(TProxySettings) error        { return tproxySupported() }
func tproxyVerifyHost(TProxySettings) error      { return tproxySupported() }
func tproxyDeactivate() error                    { return tproxySupported() }
