package controller

import (
	"go_fiber_Zoom_Report/utils"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func TestBuildDateBucketsAndDailyMetrics(t *testing.T) {
	start, end, err := utils.ParseDateRange("2026-11-05", "2026-12-04")
	if err != nil {
		t.Fatalf("ParseDateRange failed: %v", err)
	}

	dates, dateIdx := buildDateBuckets(start, end)
	if len(dates) != 30 {
		t.Fatalf("expected 30 days, got %d", len(dates))
	}
	if dates[0] != "05-11-2026" || dates[29] != "04-12-2026" {
		t.Fatalf("unexpected boundary dates: first=%s last=%s", dates[0], dates[29])
	}

	daily := makeEmptyDailySlice(dates)
	if len(daily) != 30 {
		t.Fatalf("expected 30 empty daily items, got %d", len(daily))
	}

	idx, ok := dateIdx["05-11-2026"]
	if !ok {
		t.Fatalf("expected 05-11-2026 in dateIdx")
	}
	addDailyMetric(&daily[idx], 45)
	addDailyMetric(&daily[idx], 0)

	if daily[idx].TotalTime != 45 || daily[idx].TotalCount != 2 || daily[idx].ConnectCount != 1 {
		t.Fatalf("unexpected daily metrics: %+v", daily[idx])
	}

	// Inverted range must return non-nil empty slice
	invDates, _ := buildDateBuckets(end, start)
	invSlice := makeEmptyDailySlice(invDates)
	if invSlice == nil || len(invSlice) != 0 {
		t.Fatalf("expected non-nil empty slice for inverted range, got %#v", invSlice)
	}
}

func TestCallBlockAccumulatorOrderingAndDecoding(t *testing.T) {
	var acc callBlockAcc

	emptyBlock := acc.toReportBlock()
	if emptyBlock.TotalCount != 0 || emptyBlock.FirstCallObject != nil || emptyBlock.LastCallObject != nil {
		t.Fatalf("expected empty ReportBlock, got %+v", emptyBlock)
	}

	t2 := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 11, 10, 15, 0, 0, 0, time.UTC)

	raw2, _ := bson.Marshal(bson.M{"phoneNumber": "222", "timestamp": t2, "type": "OUTGOING"})
	raw1, _ := bson.Marshal(bson.M{"phoneNumber": "111", "timestamp": t1, "type": "INCOMING"})
	raw3, _ := bson.Marshal(bson.M{"phoneNumber": "333", "timestamp": t3, "type": "MISSED"})

	acc.addCall(t2, 30, true, raw2)
	acc.addCall(t1, 0, true, raw1)
	acc.addCall(t3, 15, false, raw3) // countDur=false mimics missing lenth_in_sec

	block := acc.toReportBlock()
	if block.TotalCount != 3 {
		t.Fatalf("expected TotalCount=3, got %d", block.TotalCount)
	}
	if block.TotalDuration != 30 || block.NonZeroDurationCount != 1 || block.ZeroDurationCount != 1 {
		t.Fatalf("unexpected duration metrics: %+v", block)
	}

	firstDoc, ok := block.FirstCallObject.(bson.M)
	if !ok || firstDoc["phoneNumber"] != "111" {
		t.Fatalf("expected firstCallObject phoneNumber=111, got %#v", block.FirstCallObject)
	}
	lastDoc, ok := block.LastCallObject.(bson.M)
	if !ok || lastDoc["phoneNumber"] != "333" {
		t.Fatalf("expected lastCallObject phoneNumber=333, got %#v", block.LastCallObject)
	}
}

func TestRawBSONValueHelpers(t *testing.T) {
	rawBytes, err := bson.Marshal(bson.M{
		"durStr":   " 120 ",
		"durBad":   "",
		"durInt32": int32(45),
		"durInt64": int64(90),
		"durFloat": float64(12.8),
		"phoneNum": float64(9876543210),
		"nullVal":  nil,
	})
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	raw := bson.Raw(rawBytes)

	if got := rawIntDuration(raw.Lookup("durStr")); got != 120 {
		t.Fatalf("expected 120, got %d", got)
	}
	if got := rawIntDuration(raw.Lookup("durBad")); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
	if got := rawIntDuration(raw.Lookup("durInt32")); got != 45 {
		t.Fatalf("expected 45, got %d", got)
	}
	if got := rawIntDuration(raw.Lookup("durInt64")); got != 90 {
		t.Fatalf("expected 90, got %d", got)
	}
	if got := rawIntDuration(raw.Lookup("durFloat")); got != 12 {
		t.Fatalf("expected 12, got %d", got)
	}
	if got := rawIntDuration(raw.Lookup("missing")); got != 0 {
		t.Fatalf("expected 0 for missing, got %d", got)
	}
	if got := rawIntDuration(raw.Lookup("nullVal")); got != 0 {
		t.Fatalf("expected 0 for null, got %d", got)
	}
	if got := rawPhoneValue(raw.Lookup("phoneNum")); got != "9876543210" {
		t.Fatalf("expected 9876543210, got %q", got)
	}
	if got := ifaceToString(int32(2026)); got != "2026" {
		t.Fatalf("expected 2026, got %q", got)
	}
	if got := ifaceToString(nil); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestCRMMatchAndStaffMatchers(t *testing.T) {
	if !isValidCRMMatch("Rahul (CRM) / Amit", "Rahul") {
		t.Fatalf("expected CRM match for Rahul")
	}
	if isValidCRMMatch("Rahul / Amit (CRM)", "Rahul") {
		t.Fatalf("expected non-CRM match when CRM belongs to another segment")
	}
	if isValidCRMMatch("Rahul (CRM)", "") {
		t.Fatalf("expected empty name to not match")
	}

	matchers := buildStaffMatchers([]string{"Priya", "", "R.K (Test"})
	if !matchers[0].matches("priya sharma") {
		t.Fatalf("expected case-insensitive match for Priya")
	}
	if matchers[1].matches("anything") {
		t.Fatalf("expected empty staff name matcher to return false")
	}
	if !matchers[2].matches("r.k (test user") {
		t.Fatalf("expected fallback contains match when regex fails to compile")
	}
}

func TestDeterministicReportSortingAndNilSafety(t *testing.T) {
	reports := []StaffReport{
		{Branch: "jasola", Name: "Zoya", EmployeeID: "2"},
		{Branch: "andheri", Name: "Amit", EmployeeID: "3"},
		{Branch: "andheri", Name: "Amit", EmployeeID: "1"},
	}
	sortFinalStaffReports(reports)
	if reports[0].EmployeeID != "1" || reports[1].EmployeeID != "3" || reports[2].EmployeeID != "2" {
		t.Fatalf("unexpected sort order: %+v", reports)
	}

	if m := ensureSalesMap(nil); m == nil || m["L1"] != 0 || m["L2L3"] != 0 {
		t.Fatalf("expected initialized sales map, got %#v", m)
	}
	if y := ensureYearSalesMap(nil); y == nil {
		t.Fatalf("expected non-nil year sales map")
	}
}
