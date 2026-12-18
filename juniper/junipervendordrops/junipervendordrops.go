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

// Package junipervendordrops translates Juniper integrated-circuit vendor drop
// counters to the layout defined in the OpenConfig vendor counter guide.
//
// Junos reports each vendor drop counter as a keyed list entry:
//
//	/components/component[name=<ic>]/integrated-circuit/pipeline-counters/drop/vendor/juniper/<asic>/<category>/state/trap[name=<counter>]/count
//
// The vendor counter guide
// (https://github.com/openconfig/public/blob/master/doc/vendor_counter_guide.md)
// defines one leaf per counter:
//
//	/components/component[name=<ic>]/integrated-circuit/pipeline-counters/drop/vendor/juniper/<asic>/<category>/state/<counter>
//
// This translator converts the former to the latter. The name and rate-pps
// leaves of each list entry are not translated.
package junipervendordrops

import (
	log "github.com/golang/glog"
	"github.com/openconfig/functional-translators/ftconsts"
	"github.com/openconfig/functional-translators/ftutilities"
	"github.com/openconfig/functional-translators/translator"

	gnmipb "github.com/openconfig/gnmi/proto/gnmi"
)

const (
	vendorName = "juniper"
	// counterListName is the Junos list holding one entry per drop counter.
	counterListName = "trap"
	// counterLeafName is the leaf of a counter list entry holding the drop count.
	counterLeafName = "count"
)

var (
	translateMap = map[string][]string{
		"/openconfig/components/component/integrated-circuit/pipeline-counters/drop/vendor": {
			"/openconfig/components/component/integrated-circuit/pipeline-counters/drop/vendor/juniper",
		},
	}
	paths = ftutilities.MustStringMapPaths(translateMap)

	// nativeCountPath matches
	// /components/component/integrated-circuit/pipeline-counters/drop/vendor/juniper/<asic>/<category>/state/trap/count.
	nativeCountPath = &gnmipb.Path{
		Origin: "openconfig",
		Elem: []*gnmipb.PathElem{
			{Name: "components"}, {Name: "component"}, {Name: "integrated-circuit"},
			{Name: "pipeline-counters"}, {Name: "drop"}, {Name: "vendor"}, {Name: vendorName},
			{Name: "*"}, {Name: "*"}, {Name: "state"}, {Name: counterListName}, {Name: counterLeafName},
		},
	}
)

// New creates the Juniper vendor drops functional translator.
func New() *translator.FunctionalTranslator {
	ft, err := translator.NewFunctionalTranslator(
		translator.FunctionalTranslatorOptions{
			ID:               ftconsts.JuniperVendorDropsTranslator,
			Translate:        translate,
			OutputToInputMap: paths,
			Metadata: []*translator.FTMetadata{
				{
					Vendor: ftconsts.VendorJuniper,
				},
			},
		},
	)
	if err != nil {
		log.Fatalf("Failed to create Juniper vendor drops functional translator: %v", err)
	}
	return ft
}

// translatePath returns the vendor counter guide path for a Junos counter list
// count leaf, and false if path is not such a leaf.
func translatePath(path *gnmipb.Path) (*gnmipb.Path, bool) {
	if !ftutilities.MatchPath(path, nativeCountPath) {
		return nil, false
	}
	elems := path.GetElem()
	component := elems[1].GetKey()["name"]
	counter := elems[10].GetKey()["name"]
	if component == "" || counter == "" {
		return nil, false
	}
	return &gnmipb.Path{
		Elem: []*gnmipb.PathElem{
			{Name: "components"},
			{Name: "component", Key: map[string]string{"name": component}},
			{Name: "integrated-circuit"},
			{Name: "pipeline-counters"},
			{Name: "drop"},
			{Name: "vendor"},
			{Name: vendorName},
			{Name: elems[7].GetName()},
			{Name: elems[8].GetName()},
			{Name: "state"},
			{Name: counter},
		},
	}, true
}

func translate(sr *gnmipb.SubscribeResponse) (*gnmipb.SubscribeResponse, error) {
	n := sr.GetUpdate()
	if n == nil {
		return nil, nil
	}
	var updates []*gnmipb.Update
	for _, u := range n.GetUpdate() {
		out, ok := translatePath(ftutilities.Join(n.GetPrefix(), u.GetPath()))
		if !ok {
			continue
		}
		updates = append(updates, &gnmipb.Update{
			Path: out,
			Val:  &gnmipb.TypedValue{Value: &gnmipb.TypedValue_UintVal{UintVal: u.GetVal().GetUintVal()}},
		})
	}
	var deletes []*gnmipb.Path
	for _, d := range n.GetDelete() {
		if out, ok := translatePath(ftutilities.Join(n.GetPrefix(), d)); ok {
			deletes = append(deletes, out)
		}
	}
	if len(updates) == 0 && len(deletes) == 0 {
		return nil, nil
	}
	return &gnmipb.SubscribeResponse{
		Response: &gnmipb.SubscribeResponse_Update{
			Update: &gnmipb.Notification{
				Timestamp: n.GetTimestamp(),
				Prefix: &gnmipb.Path{
					Origin: "openconfig",
					Target: n.GetPrefix().GetTarget(),
				},
				Update: updates,
				Delete: deletes,
			},
		},
	}, nil
}
