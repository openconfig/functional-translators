// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package junipervendordrops

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	gnmipb "github.com/openconfig/gnmi/proto/gnmi"
)

func nativePath(component, asic, category, counter, leaf string) *gnmipb.Path {
	return &gnmipb.Path{
		Elem: []*gnmipb.PathElem{
			{Name: "components"},
			{Name: "component", Key: map[string]string{"name": component}},
			{Name: "integrated-circuit"},
			{Name: "pipeline-counters"},
			{Name: "drop"},
			{Name: "vendor"},
			{Name: "juniper"},
			{Name: asic},
			{Name: category},
			{Name: "state"},
			{Name: "trap", Key: map[string]string{"name": counter}},
			{Name: leaf},
		},
	}
}

func ocPath(component, asic, category, counter string) *gnmipb.Path {
	return &gnmipb.Path{
		Elem: []*gnmipb.PathElem{
			{Name: "components"},
			{Name: "component", Key: map[string]string{"name": component}},
			{Name: "integrated-circuit"},
			{Name: "pipeline-counters"},
			{Name: "drop"},
			{Name: "vendor"},
			{Name: "juniper"},
			{Name: asic},
			{Name: category},
			{Name: "state"},
			{Name: counter},
		},
	}
}

func uintVal(v uint64) *gnmipb.TypedValue {
	return &gnmipb.TypedValue{Value: &gnmipb.TypedValue_UintVal{UintVal: v}}
}

func strVal(v string) *gnmipb.TypedValue {
	return &gnmipb.TypedValue{Value: &gnmipb.TypedValue_StringVal{StringVal: v}}
}

func TestTranslate(t *testing.T) {
	const ic = "FPC0:PIC0:NPU1"
	tests := []struct {
		desc string
		in   *gnmipb.SubscribeResponse
		want *gnmipb.SubscribeResponse
	}{{
		desc: "count leaves are flattened, name and rate-pps are dropped",
		in: &gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_Update{Update: &gnmipb.Notification{
			Timestamp: 42,
			Prefix:    &gnmipb.Path{Origin: "openconfig", Target: "dut"},
			Update: []*gnmipb.Update{
				{Path: nativePath(ic, "bt-asic", "packet-processing", "sw-irp-nh-discard-sample", "count"), Val: uintVal(5012)},
				{Path: nativePath(ic, "bt-asic", "packet-processing", "sw-irp-nh-discard-sample", "name"), Val: strVal("sw-irp-nh-discard-sample")},
				{Path: nativePath(ic, "bt-asic", "packet-processing", "sw-irp-nh-discard-sample", "rate-pps"), Val: uintVal(0)},
				{Path: nativePath(ic, "bt-asic", "urpf", "dlu-ipipe-err-trapcode-rpf[0]", "count"), Val: uintVal(7)},
			},
		}}},
		want: &gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_Update{Update: &gnmipb.Notification{
			Timestamp: 42,
			Prefix:    &gnmipb.Path{Origin: "openconfig", Target: "dut"},
			Update: []*gnmipb.Update{
				{Path: ocPath(ic, "bt-asic", "packet-processing", "sw-irp-nh-discard-sample"), Val: uintVal(5012)},
				{Path: ocPath(ic, "bt-asic", "urpf", "dlu-ipipe-err-trapcode-rpf[0]"), Val: uintVal(7)},
			},
		}}},
	}, {
		desc: "prefix holding the path to the counter list is joined",
		in: &gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_Update{Update: &gnmipb.Notification{
			Prefix: &gnmipb.Path{Origin: "openconfig", Elem: nativePath(ic, "bt-asic", "adverse", "x", "count").GetElem()[:10]},
			Update: []*gnmipb.Update{{
				Path: &gnmipb.Path{Elem: []*gnmipb.PathElem{{Name: "trap", Key: map[string]string{"name": "dlu-ucode-discard"}}, {Name: "count"}}},
				Val:  uintVal(3),
			}},
		}}},
		want: &gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_Update{Update: &gnmipb.Notification{
			Prefix: &gnmipb.Path{Origin: "openconfig"},
			Update: []*gnmipb.Update{{Path: ocPath(ic, "bt-asic", "adverse", "dlu-ucode-discard"), Val: uintVal(3)}},
		}}},
	}, {
		desc: "deletes are translated",
		in: &gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_Update{Update: &gnmipb.Notification{
			Delete: []*gnmipb.Path{nativePath(ic, "bt-asic", "adverse", "dlu-ucode-discard", "count")},
		}}},
		want: &gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_Update{Update: &gnmipb.Notification{
			Prefix: &gnmipb.Path{Origin: "openconfig"},
			Delete: []*gnmipb.Path{ocPath(ic, "bt-asic", "adverse", "dlu-ucode-discard")},
		}}},
	}, {
		desc: "unrelated and malformed paths are ignored",
		in: &gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_Update{Update: &gnmipb.Notification{
			Update: []*gnmipb.Update{
				{Path: nativePath(ic, "bt-asic", "adverse", "", "count"), Val: uintVal(1)},
				{Path: ocPath(ic, "bt-asic", "adverse", "already-flat"), Val: uintVal(1)},
			},
		}}},
		want: nil,
	}, {
		desc: "sync response is ignored",
		in:   &gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_SyncResponse{SyncResponse: true}},
		want: nil,
	}}
	ft := New()
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := ft.Translate(tc.in)
			if err != nil {
				t.Fatalf("Translate() returned unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("Translate() returned unexpected diff (-want +got):\n%s", diff)
			}
		})
	}
}
