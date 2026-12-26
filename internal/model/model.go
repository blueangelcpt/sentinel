// Package model holds the wire types shared by the agent, the server and the
// web console. The TypeScript mirror is web/src/telemetry/schema.ts.
package model

import (
	"crypto/sha256"
	"fmt"
)

// Version is stamped at build time with -ldflags.
var Version = "0.1.0-dev"

type Core struct {
	ID   int    `json:"id"`
	Kind string `json:"kind"`
}

type CPU struct {
	Model      string   `json:"model"`
	Short      string   `json:"short"`
	Sockets    int      `json:"sockets"`
	Threads    int      `json:"threads"`
	BaseGHz    *float64 `json:"baseGhz"`
	BoostGHz   *float64 `json:"boostGhz"`
	TDPWatts   *float64 `json:"tdpWatts"`
	Throttling string   `json:"throttling"`
	Cores      []Core   `json:"cores"`
}

type GPU struct {
	ID        string `json:"id"`
	Index     int    `json:"index"`
	Model     string `json:"model"`
	Short     string `json:"short"`
	Kind      string `json:"kind"`
	VRAMBytes *int64 `json:"vramBytes"`
	Driver    string `json:"driver"`
}

type Module struct {
	Slot  string  `json:"slot"`
	Bytes *int64  `json:"bytes"`
	Speed *int    `json:"speed"`
	Part  *string `json:"part"`
}

type Memory struct {
	TotalBytes int64    `json:"totalBytes"`
	Unified    bool     `json:"unified"`
	Type       string   `json:"type"`
	SwapBytes  int64    `json:"swapBytes"`
	Modules    []Module `json:"modules"`
}

// SmartAttribute is one line of a drive's own health report. Count is set only
// for counts of bad sectors and errors, where a rise means trouble.
type SmartAttribute struct {
	ID        int          `json:"id"`
	Name      string       `json:"name"`
	Value     *int         `json:"value"`
	Worst     *int         `json:"worst"`
	Threshold *int         `json:"threshold"`
	Raw       string       `json:"raw"`
	State     string       `json:"state"` // ok | deteriorating | failing
	Count     *int64       `json:"count,omitempty"`
	History   []SmartCount `json:"history,omitempty"` // kept by the server
}

type SmartCount struct {
	At  int64 `json:"at"`
	Raw int64 `json:"raw"`
}

type Disk struct {
	ID                string           `json:"id"`
	Bay               *int             `json:"bay"`
	Label             string           `json:"label"`
	Device            string           `json:"device"`
	Kind              string           `json:"kind"`
	Vendor            string           `json:"vendor"`
	Model             string           `json:"model"`
	Serial            string           `json:"serial"`
	Firmware          string           `json:"firmware"`
	Interface         string           `json:"interface"`
	CapacityBytes     int64            `json:"capacityBytes"`
	UsageAttributable bool             `json:"usageAttributable"`
	Smart             string           `json:"smart"`
	SmartDetail       string           `json:"smartDetail,omitempty"`
	PowerOnHours      *int64           `json:"powerOnHours"`
	Attributes        []SmartAttribute `json:"attributes"`
}

type Volume struct {
	ID         string   `json:"id"`
	Label      string   `json:"label"`
	Mount      string   `json:"mount"`
	FS         string   `json:"fs"`
	Kind       string   `json:"kind"`
	Technology string   `json:"technology,omitempty"`
	TotalBytes int64    `json:"totalBytes"`
	DiskIDs    []string `json:"diskIds"`
	PoolID     string   `json:"poolId,omitempty"`
	Note       string   `json:"note,omitempty"`
}

type Battery struct {
	State string `json:"state"`
}

type Capability struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

// Sensor describes one measurement. Value is nil when there is no reading;
// zero always means a measured zero.
type Sensor struct {
	Key          string   `json:"key"`
	Label        string   `json:"label"`
	Component    string   `json:"component"`
	Quantity     string   `json:"quantity"`
	Source       string   `json:"source"`
	LimitClass   string   `json:"limitClass,omitempty"`
	Availability string   `json:"availability"`
	Detail       string   `json:"detail,omitempty"`
	Value        *float64 `json:"value"`
	At           *int64   `json:"at"`
	Min          *float64 `json:"min"`
	Max          *float64 `json:"max"`
	Avg          *float64 `json:"avg"`
}

// Inventory is what an agent knows about its machine. It changes rarely.
type Inventory struct {
	Name         string       `json:"name"`
	OS           string       `json:"os"`
	OSVersion    string       `json:"osVersion"`
	IP           string       `json:"ip"`
	MACs         []string     `json:"macs,omitempty"`
	Board        string       `json:"board"`
	AgentVersion string       `json:"agentVersion"`
	BootedAt     *int64       `json:"bootedAt"`
	CPU          CPU          `json:"cpu"`
	GPUs         []GPU        `json:"gpus"`
	Memory       Memory       `json:"memory"`
	Disks        []Disk       `json:"disks"`
	Volumes      []Volume     `json:"volumes"`
	Battery      *Battery     `json:"battery"`
	Capabilities []Capability `json:"capabilities"`
	Sensors      []Sensor     `json:"sensors,omitempty"`
}

// EnrolRequest introduces an agent. ID and Token are generated by the agent on
// first start; the server stores only a hash of the token.
type EnrolRequest struct {
	ID           string `json:"id"`
	Token        string `json:"token"`
	Key          string `json:"key,omitempty"`
	Name         string `json:"name"`
	OS           string `json:"os"`
	OSVersion    string `json:"osVersion"`
	AgentVersion string `json:"agentVersion"`
}

type EnrolReply struct {
	State string `json:"state"` // enrolled | pending
}

// Report is one batch of readings. Boot and Seq let the server drop repeats
// and late arrivals.
type Report struct {
	Boot      string              `json:"boot"`
	Seq       uint64              `json:"seq"`
	Inventory *Inventory          `json:"inventory,omitempty"`
	Values    map[string]*float64 `json:"values"`
}

type ReportReply struct {
	SampleSeconds int  `json:"sampleSeconds"`
	SmartMinutes  int  `json:"smartMinutes"`
	NeedInventory bool `json:"needInventory"`
}

type Limits struct {
	Warn      float64 `json:"warn"`
	Crit      float64 `json:"crit"`
	Direction string  `json:"direction"`
}

// Fingerprint is a short code shown on both sides, so the owner can tell which
// computer is asking to join.
func Fingerprint(token string) string {
	h := sha256.Sum256([]byte("sentinel-fingerprint:" + token))
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", h[0], h[1], h[2], h[3], h[4], h[5])
}
