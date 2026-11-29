/*
Copyright 2023 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package csi

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

const (
	// StorageIDKey is the ID of the Proxmox storage
	StorageIDKey = "storage"
	// StorageFormatKey is the disk format, can be one of "raw", "qcow2", only for file storage devices
	StorageFormatKey = "storageFormat"
	// StorageCacheKey is the cache type, can be one of "directsync", "none", "writeback", "writethrough"
	StorageCacheKey = "cache"
	// StorageDiscardKey enables TRIM/UNMAP pass-through, can be one of "on", "ignore".
	// Setting ssd implies "on", this key allows it without SSD emulation.
	StorageDiscardKey = "discard"
	// StorageSSDKey is it ssd disk
	StorageSSDKey = "ssd"

	// StorageDiskIOPSKey is maximum r/w I/O in operations per second
	StorageDiskIOPSKey = "diskIOPS"
	// StorageDiskMBpsKey is maximum r/w throughput in MB/s
	StorageDiskMBpsKey = "diskMBps"

	// StorageBlockSizeKey the block size when formatting a volume
	StorageBlockSizeKey = "blockSize"

	// StorageInodeSizeKey the inode size when formatting a volume
	StorageInodeSizeKey = "inodeSize"
)

// StorageParameters contains storage parameters
//
// json - tags are used to map the struct to the Kubernetes resource
// cfg  - tags are used to map the struct to the Proxmox API
type StorageParameters struct {
	StorageID     string `json:"storage"`
	StorageFormat string `json:"storageFormat"`

	AIO            string `json:"aio,omitempty"            cfg:"aio"`
	Backup         *bool  `json:"backup,omitempty"         cfg:"backup"`
	Cache          string `json:"cache,omitempty"          cfg:"cache"`
	Discard        string `json:"discard,omitempty"        cfg:"discard,omitempty"`
	IOThread       bool   `json:"iothread"                 cfg:"iothread,omitempty"`
	IopsRead       *int   `json:"diskIOPSRead"             cfg:"iops_rd,omitempty"`
	IopsWrite      *int   `json:"diskIOPSWrite"            cfg:"iops_wr,omitempty"`
	ReadSpeedMbps  *int   `json:"diskMBpsRead"             cfg:"mbps_rd,omitempty"`
	WriteSpeedMbps *int   `json:"diskMBpsWrite"            cfg:"mbps_wr,omitempty"`
	SSD            *bool  `json:"ssd,omitempty"            cfg:"ssd,omitempty"`
	ReadOnly       *bool  `json:"-"                        cfg:"ro,omitempty"`
	Iops           *int   `json:"diskIOPS"`
	SpeedMbps      *int   `json:"diskMBps"`
	BlockSize      *int   `json:"blockSize"`
	InodeSize      *int   `json:"inodeSize"`

	IopsMax                 *int `json:"diskIOPSMax"`
	IopsMaxLength           *int `json:"diskIOPSMaxLength"`
	IopsReadMax             *int `json:"diskIOPSReadMax"        cfg:"iops_rd_max,omitempty"`
	IopsWriteMax            *int `json:"diskIOPSWriteMax"       cfg:"iops_wr_max,omitempty"`
	IopsReadMaxLength       *int `json:"diskIOPSReadMaxLength"  cfg:"iops_rd_max_length,omitempty"`
	IopsWriteMaxLength      *int `json:"diskIOPSWriteMaxLength" cfg:"iops_wr_max_length,omitempty"`
	SpeedMbpsMax            *int `json:"diskMBpsMax"`
	SpeedMbpsMaxLength      *int `json:"diskMBpsMaxLength"`
	ReadSpeedMbpsMax        *int `json:"diskMBpsReadMax"        cfg:"mbps_rd_max,omitempty"`
	WriteSpeedMbpsMax       *int `json:"diskMBpsWriteMax"       cfg:"mbps_wr_max,omitempty"`
	ReadSpeedMbpsMaxLength  *int `json:"diskMBpsReadMaxLength"  cfg:"bps_rd_max_length,omitempty"`
	WriteSpeedMbpsMaxLength *int `json:"diskMBpsWriteMaxLength" cfg:"bps_wr_max_length,omitempty"`

	Replicate         bool   `json:"replicate,omitempty"   cfg:"replicate"`
	ReplicateSchedule string `json:"replicateSchedule,omitempty"`
	ReplicateZones    string `json:"replicateZones,omitempty"`

	ResizeRequired  *bool `json:"resizeRequired,omitempty"`
	ResizeSizeBytes int64 `json:"resizeSizeBytes,omitempty"`
}

// ModifyVolumeParameters contains parameters to modify a volume
//
// json - tags are used to map the struct to the Kubernetes resource
// cfg  - tags are used to map the struct to the Proxmox API
type ModifyVolumeParameters struct {
	Backup         *bool   `json:"backup,omitempty"         cfg:"backup"`
	Discard        *string `json:"discard,omitempty"        cfg:"discard,omitempty"`
	IopsRead       *int    `json:"diskIOPSRead,omitempty"   cfg:"iops_rd,omitempty"`
	IopsWrite      *int    `json:"diskIOPSWrite,omitempty"  cfg:"iops_wr,omitempty"`
	ReadSpeedMbps  *int    `json:"diskMBpsRead,omitempty"   cfg:"mbps_rd,omitempty"`
	WriteSpeedMbps *int    `json:"diskMBpsWrite,omitempty"  cfg:"mbps_wr,omitempty"`
	Iops           *int    `json:"diskIOPS,omitempty"`
	SpeedMbps      *int    `json:"diskMBps,omitempty"`

	IopsMax                 *int `json:"diskIOPSMax,omitempty"`
	IopsMaxLength           *int `json:"diskIOPSMaxLength,omitempty"`
	IopsReadMax             *int `json:"diskIOPSReadMax,omitempty"        cfg:"iops_rd_max,omitempty"`
	IopsWriteMax            *int `json:"diskIOPSWriteMax,omitempty"       cfg:"iops_wr_max,omitempty"`
	IopsReadMaxLength       *int `json:"diskIOPSReadMaxLength,omitempty"  cfg:"iops_rd_max_length,omitempty"`
	IopsWriteMaxLength      *int `json:"diskIOPSWriteMaxLength,omitempty" cfg:"iops_wr_max_length,omitempty"`
	SpeedMbpsMax            *int `json:"diskMBpsMax,omitempty"`
	SpeedMbpsMaxLength      *int `json:"diskMBpsMaxLength,omitempty"`
	ReadSpeedMbpsMax        *int `json:"diskMBpsReadMax,omitempty"        cfg:"mbps_rd_max,omitempty"`
	WriteSpeedMbpsMax       *int `json:"diskMBpsWriteMax,omitempty"       cfg:"mbps_wr_max,omitempty"`
	ReadSpeedMbpsMaxLength  *int `json:"diskMBpsReadMaxLength,omitempty"  cfg:"bps_rd_max_length,omitempty"`
	WriteSpeedMbpsMaxLength *int `json:"diskMBpsWriteMaxLength,omitempty" cfg:"bps_wr_max_length,omitempty"`

	ReplicateSchedule string `json:"replicateSchedule,omitempty"`
}

// ExtractParameters extracts storage parameters from a map and sets default values.
func ExtractParameters(parameters map[string]string) (StorageParameters, error) {
	p := StorageParameters{
		Backup:    new(false),
		Replicate: false,
		IOThread:  true,
	}

	err := unmarshalTag(parameters, &p, "json")
	if err != nil {
		return p, err
	}

	// SSD emulation implies discard, unless discard was set explicitly.
	if p.Discard == "" && p.SSD != nil && *p.SSD {
		p.Discard = "on"
	}

	p.IopsRead = directionLimit(p.IopsRead, p.Iops)
	p.IopsWrite = directionLimit(p.IopsWrite, p.Iops)
	p.IopsReadMax = directionLimit(p.IopsReadMax, p.IopsMax)
	p.IopsWriteMax = directionLimit(p.IopsWriteMax, p.IopsMax)

	if p.IopsReadMax != nil {
		p.IopsReadMaxLength = directionLimit(p.IopsReadMaxLength, p.IopsMaxLength)
	}

	if p.IopsWriteMax != nil {
		p.IopsWriteMaxLength = directionLimit(p.IopsWriteMaxLength, p.IopsMaxLength)
	}

	p.ReadSpeedMbps = directionLimit(p.ReadSpeedMbps, p.SpeedMbps)
	p.WriteSpeedMbps = directionLimit(p.WriteSpeedMbps, p.SpeedMbps)
	p.ReadSpeedMbpsMax = directionLimit(p.ReadSpeedMbpsMax, p.SpeedMbpsMax)
	p.WriteSpeedMbpsMax = directionLimit(p.WriteSpeedMbpsMax, p.SpeedMbpsMax)

	if p.ReadSpeedMbpsMax != nil {
		p.ReadSpeedMbpsMaxLength = directionLimit(p.ReadSpeedMbpsMaxLength, p.SpeedMbpsMaxLength)
	}

	if p.WriteSpeedMbpsMax != nil {
		p.WriteSpeedMbpsMaxLength = directionLimit(p.WriteSpeedMbpsMaxLength, p.SpeedMbpsMaxLength)
	}

	if err := checkMaxLength("diskIOPSMaxLength", p.IopsMaxLength, p.IopsReadMax, p.IopsWriteMax); err != nil {
		return p, err
	}

	if err := checkMaxLength("diskMBpsMaxLength", p.SpeedMbpsMaxLength, p.ReadSpeedMbpsMax, p.WriteSpeedMbpsMax); err != nil {
		return p, err
	}

	for _, err := range []error{
		checkLimit("diskIOPSRead", p.IopsRead, p.IopsReadMax, p.IopsReadMaxLength),
		checkLimit("diskIOPSWrite", p.IopsWrite, p.IopsWriteMax, p.IopsWriteMaxLength),
		checkLimit("diskMBpsRead", p.ReadSpeedMbps, p.ReadSpeedMbpsMax, p.ReadSpeedMbpsMaxLength),
		checkLimit("diskMBpsWrite", p.WriteSpeedMbps, p.WriteSpeedMbpsMax, p.WriteSpeedMbpsMaxLength),
	} {
		if err != nil {
			return p, err
		}
	}

	return p, nil
}

// ToMap converts storage parameters to kubernetes map of string.
func (p StorageParameters) ToMap() map[string]string {
	m := make(map[string]string)
	mapByTag(p, m, "json")

	return m
}

// ToCFG converts storage parameters to proxmox map of string.
func (p StorageParameters) ToCFG() map[string]string {
	m := make(map[string]string)
	mapByTag(p, m, "cfg")

	return m
}

// ExtractModifyVolumeParameters extracts modify volume parameters from a map.
func ExtractModifyVolumeParameters(parameters map[string]string) (ModifyVolumeParameters, error) {
	p := ModifyVolumeParameters{}

	err := unmarshalTag(parameters, &p, "json")
	if err != nil {
		return p, err
	}

	p.IopsRead = directionLimit(p.IopsRead, p.Iops)
	p.IopsWrite = directionLimit(p.IopsWrite, p.Iops)
	p.IopsReadMax = directionLimit(p.IopsReadMax, p.IopsMax)
	p.IopsWriteMax = directionLimit(p.IopsWriteMax, p.IopsMax)

	if p.IopsReadMax != nil {
		p.IopsReadMaxLength = directionLimit(p.IopsReadMaxLength, p.IopsMaxLength)
	}

	if p.IopsWriteMax != nil {
		p.IopsWriteMaxLength = directionLimit(p.IopsWriteMaxLength, p.IopsMaxLength)
	}

	p.ReadSpeedMbps = directionLimit(p.ReadSpeedMbps, p.SpeedMbps)
	p.WriteSpeedMbps = directionLimit(p.WriteSpeedMbps, p.SpeedMbps)
	p.ReadSpeedMbpsMax = directionLimit(p.ReadSpeedMbpsMax, p.SpeedMbpsMax)
	p.WriteSpeedMbpsMax = directionLimit(p.WriteSpeedMbpsMax, p.SpeedMbpsMax)

	if p.ReadSpeedMbpsMax != nil {
		p.ReadSpeedMbpsMaxLength = directionLimit(p.ReadSpeedMbpsMaxLength, p.SpeedMbpsMaxLength)
	}

	if p.WriteSpeedMbpsMax != nil {
		p.WriteSpeedMbpsMaxLength = directionLimit(p.WriteSpeedMbpsMaxLength, p.SpeedMbpsMaxLength)
	}

	return p, nil
}

// MergeMap converts ModifyVolumeParameters to a map of string and merge it with the provided map.
func (p ModifyVolumeParameters) MergeMap(orig map[string]string) map[string]string {
	m := map[string]string{}
	mapByTag(p, m, "json")

	for key, value := range orig {
		if m[key] != "" {
			continue
		}

		m[key] = value
	}

	return m
}

// ToCFG converts ModifyVolumeParameters to proxmox map of string.
func (p ModifyVolumeParameters) ToCFG() map[string]string {
	m := map[string]string{}
	mapByTag(p, m, "cfg")

	return m
}

// directionLimit returns the limit of one direction, or the r/w limit when the direction has none.
func directionLimit(direction *int, combined *int) *int {
	if direction != nil || combined == nil || *combined <= 0 {
		return direction
	}

	return new(*combined)
}

// checkLimit returns an error for the limits of one direction that QEMU rejects.
func checkLimit(key string, base *int, burst *int, length *int) error {
	if burst != nil && *burst > 0 {
		if base == nil || *base <= 0 {
			return fmt.Errorf("parameters %sMax requires %s", key, key)
		}

		if *burst < *base {
			return fmt.Errorf("parameters %sMax must not be lower than %s", key, key)
		}
	} else if length != nil && *length > 1 {
		return fmt.Errorf("parameters %sMaxLength requires %sMax", key, key)
	}

	return nil
}

// checkMaxLength returns an error for a r/w burst length that no direction has a burst for.
func checkMaxLength(key string, length *int, read *int, write *int) error {
	if length != nil && *length > 1 && read == nil && write == nil {
		return fmt.Errorf("parameters %s requires a burst limit", key)
	}

	return nil
}

func mapByTag(p any, m map[string]string, tag string) {
	val := reflect.ValueOf(p)
	for i := range val.NumField() {
		tag := reflect.TypeOf(p).Field(i).Tag.Get(tag)
		if tag == "" || tag == "-" {
			continue
		}

		params := strings.Split(tag, ",")
		tag = params[0]

		fieldValue := val.Field(i)
		if fieldValue.Kind() == reflect.Pointer {
			if fieldValue.IsNil() {
				continue
			}

			fieldValue = fieldValue.Elem()
		}

		switch v := fieldValue.Interface().(type) {
		case string:
			if v != "" {
				m[tag] = v
			}
		case int, int32, int64:
			val := fmt.Sprintf("%d", v)
			if val != "0" {
				m[tag] = val
			}
		case bool:
			if v {
				m[tag] = "1"
			} else {
				m[tag] = "0"
			}
		}
	}
}

func unmarshalTag(m map[string]string, p any, tag string) error {
	ps := reflect.ValueOf(p).Elem()
	for i := 0; i < ps.NumField(); i++ {
		f := ps.Field(i)

		if !f.CanInterface() {
			continue
		}

		tag := ps.Type().Field(i).Tag.Get(tag)
		if tag == "" || tag == "-" {
			continue
		}

		fieldName, _, _ := strings.Cut(tag, ",")
		if v := m[fieldName]; v != "" {
			if f.Kind() == reflect.Pointer {
				switch f.Type().Elem().Kind() { //nolint:exhaustive
				case reflect.String:
					f.Set(reflect.ValueOf(new(v)))
				case reflect.Bool:
					val, _ := strconv.ParseBool(v) // nolint:errcheck
					f.Set(reflect.ValueOf(new(val)))
				case reflect.Int, reflect.Int32, reflect.Int64:
					i, err := strconv.ParseInt(v, 10, f.Type().Elem().Bits())
					if err != nil {
						return fmt.Errorf("parameters %s must be a number", fieldName)
					}

					newVal := reflect.New(f.Type().Elem())
					newVal.Elem().SetInt(i)
					f.Set(newVal)
				}
			} else {
				switch f.Kind() { //nolint:exhaustive
				case reflect.String:
					f.Set(reflect.ValueOf(v))
				case reflect.Bool:
					val, _ := strconv.ParseBool(v) // nolint:errcheck
					f.Set(reflect.ValueOf(val))
				case reflect.Int, reflect.Int32, reflect.Int64:
					i, err := strconv.ParseInt(v, 10, f.Type().Bits())
					if err != nil {
						return fmt.Errorf("parameters %s must be a number", fieldName)
					}

					f.SetInt(i)
				}
			}
		}
	}

	return nil
}
