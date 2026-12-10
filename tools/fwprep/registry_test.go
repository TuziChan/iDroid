// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"testing"
)

func findTestNode(n *regNode, name string) *regNode {
	if n.name == name {
		return n
	}
	for _, child := range n.children {
		if found := findTestNode(child, name); found != nil {
			return found
		}
	}
	return nil
}

func findTestClass(n *regNode, class string) *regNode {
	if n.class == class {
		return n
	}
	for _, child := range n.children {
		if found := findTestClass(child, class); found != nil {
			return found
		}
	}
	return nil
}

func TestRegistryUsesTargetDeviceAndCapabilities(t *testing.T) {
	target := testTarget(t)
	target.Device.Product = "iPadTest,1"
	target.Device.Board = "JTESTAP"
	target.Device.SerialNumber = "TESTSERIAL"
	target.Device.ChipID = 0x9999
	target.Device.Panel.Scale = 2
	target.Capabilities["touchscreen"] = true
	target.Capabilities["buttons"] = false
	tree := &dtNode{children: []*dtNode{{}, {}, {}, {}, {}}}
	tree.children[0].props = []dtProp{{name: "name", value: []byte("chosen\x00")}}
	tree.children[1].props = []dtProp{{name: "name", value: []byte("filesystems\x00")},
		{name: "e-apfs", value: []byte{1}}}
	tree.children[2].props = []dtProp{{name: "name", value: []byte("wlan\x00")}}
	tree.children[3].props = []dtProp{{name: "name", value: []byte("baseband\x00")}}
	tree.children[4].props = []dtProp{{name: "name", value: []byte("disp0\x00")}}
	root := buildRegistry(target, tree)
	platform := root.children[0]
	if platform.name != "JTESTAP" {
		t.Fatalf("platform = %s", platform.name)
	}
	model, _ := platform.props.get("model")
	if !bytes.Equal(model.(vData), []byte("iPadTest,1\x00")) {
		t.Fatalf("model = %q", model)
	}
	serial, _ := platform.props.get("IOPlatformSerialNumber")
	if serial.(vStr) != "TESTSERIAL" {
		t.Fatalf("serial = %v", serial)
	}
	chosen := findTestNode(root, "chosen")
	scale, _ := chosen.props.get("display-scale")
	if !bytes.Equal(scale.(vData), u32(2)) {
		t.Fatalf("display scale = %v", scale)
	}
	if findTestNode(root, "wlan") != nil || findTestNode(root, "baseband") != nil {
		t.Fatal("unsupported radios remain in the registry")
	}
	if findTestNode(root, "buttons") != nil || findTestNode(root, "touchscreen") == nil {
		t.Fatal("input capabilities were not applied")
	}
	filesystems := findTestNode(root, "filesystems")
	if _, i := filesystems.props.get("e-apfs"); i >= 0 {
		t.Fatal("e-apfs remains despite the target capability")
	}
	if findTestClass(root, "IOMobileFramebufferShim") == nil {
		t.Fatal("the target display node did not get a framebuffer service")
	}
	battery := findTestClass(root, "AppleSmartBattery")
	if battery == nil {
		t.Fatal("IOPS has no internal battery service")
	}
	powerSource := false
	for _, class := range battery.chain {
		powerSource = powerSource || class == "IOPMPowerSource"
	}
	if !powerSource {
		t.Fatalf("battery chain = %v", battery.chain)
	}
	if typ, _ := battery.props.get("Type"); typ.(vStr) != "InternalBattery" {
		t.Fatalf("battery type = %v", typ)
	}
	// Without IONetworkStack, configd's InterfaceNamer publishes its Quiet state only
	// after 300 s, and SystemConfiguration's waiters (Settings) hang that long.
	if findTestClass(root, "IONetworkStack") == nil {
		t.Fatal("configd's InterfaceNamer has no IONetworkStack to open")
	}
}
