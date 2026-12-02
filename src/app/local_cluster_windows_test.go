//go:build windows

package main

import "testing"

func TestLocalClusterReadingFindsNodesAndSharedVolumes(t *testing.T) {
	info := localClusterParse([]string{"noise", localClusterPrefix + `{"cluster":"HVCL01","nodes":[{"name":"HOST01","state":"Up"},{"name":"HOST02","state":"Up"}],"csvs":["C:\\ClusterStorage\\Volume1"],"error":""}`})
	if info.Cluster != "HVCL01" || len(info.Nodes) != 2 {
		t.Fatalf("reading = %+v", info)
	}
	if !localClusterHas(info, "host02") || !localClusterHas(info, "HOST02.example.com") || localClusterHas(info, "HOST03") {
		t.Fatalf("node match wrong: %+v", info)
	}
	if !localClusterOnCSV(info, `C:\ClusterStorage\Volume1\Hyper-V\VM1`) || localClusterOnCSV(info, `D:\Hyper-V\VM1`) {
		t.Fatal("CSV match wrong")
	}
	if none := localClusterParse([]string{localClusterPrefix + `{"cluster":"","nodes":[],"csvs":[],"error":"not a cluster node"}`}); none.Cluster != "" || localClusterHas(none, "HOST01") {
		t.Fatalf("a computer outside a cluster = %+v", none)
	}
	if bad := localClusterParse([]string{"nothing"}); bad.Error == "" {
		t.Fatal("no answer should be an error")
	}
}
