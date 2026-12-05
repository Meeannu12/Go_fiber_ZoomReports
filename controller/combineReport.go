package controller

import (
	"context"
	"fmt"
	"go_fiber_Zoom_Report/config"
	"go_fiber_Zoom_Report/models"
	"go_fiber_Zoom_Report/utils"
	"regexp"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Staff struct {
	EmployeeID string `bson:"employeeId" json:"employeeId"`
	Name       string `bson:"name" json:"name"`
	Branch     string `bson:"branch" json:"branch"`
	Profile    string `bson:"profile" json:"profile"`
	Device     bool   `bson:"device" json:"device"`
}

type StaffReport struct {
	Name              string                    `json:"name"`
	Branch            string                    `json:"branch"`
	EmployeeID        string                    `json:"employeeId"`
	Profile           string                    `json:"profile"`
	Device            bool                      `bson:"device" json:"device"`
	Attendee          int                       `json:"attendee"`
	TotalAttendee     int                       `json:"totalAttendees"`
	Sales             map[string]int            `json:"sales"`
	YearSale          map[string]map[string]int `json:"yearSale"`
	CRMSales          map[string]int            `json:"crmSales"`
	CRMLeadsCount     int64                     `json:"crmLeadCount"`
	TotalCrmLeadCount int64                     `json:"totalCrmLeadCount"`
	Ov                int64                     `json:"ov"`
	Tov               int64                     `json:"tov"`
	DilerReport       ReportBlock               `json:"dilerReport"`
	CRMReport         ReportBlock               `json:"crmReport"`
	AdvisorReport     ReportBlock               `json:"advisorReport"`
	AvyuktaReport     ReportBlock               `json:"avyuktaReport"`
	OfficePhoneReport ReportBlock               `json:"officeCallReport"`
}

type StaffDailyReport struct {
	Name              string                    `json:"name"`
	Branch            string                    `json:"branch"`
	EmployeeID        string                    `json:"employeeId"`
	Profile           string                    `json:"profile"`
	Device            bool                      `bson:"device" json:"device"`
	CallCount         int64                     `json:"callCount"`
	Attendee          int                       `json:"attendee"`
	TotalAttendee     int                       `json:"totalAttendees"`
	Registration      int                       `json:"registration"`
	TotalRegistration int                       `json:"totalRegistration"`
	Intrested         int                       `json:"intrested"`
	TotalIntrested    int                       `json:"totalIntrested"`
	Sales             map[string]int            `json:"sales"`
	YearSale          map[string]map[string]int `json:"yearSale"`
	CRMSales          map[string]int            `json:"crmSales"`
	CRMLeadsCount     int64                     `json:"crmLeadCount"`
	TotalCrmLeadCount int64                     `json:"totalCrmLeadCount"`
	Ov                int64                     `json:"ov"`
	Tov               int64                     `json:"tov"`
	DilerReport       []EveryDayReport          `json:"dilerReport"`
	CRMReport         []EveryDayReport          `json:"crmReport"`
	AdvisorReport     []EveryDayReport          `json:"advisorReport"`
	AvyuktaReport     []EveryDayReport          `json:"avyuktaReport"`
	OfficePhoneReport []EveryDayReport          `json:"officeCallReport"`
}

type EveryDayReport struct {
	Date         string `bson:"_id" json:"date"`
	TotalTime    int    `bson:"totalTime" json:"totalTime"`
	TotalCount   int    `bson:"totalCount" json:"totalCount"`
	ConnectCount int    `bson:"connectCount" json:"connectCount"`
}

type ReportBlock struct {
	TotalCount           int         `json:"totalCount"`
	NonZeroDurationCount int         `json:"nonZeroDurationCount"`
	ZeroDurationCount    int         `json:"zeroDurationCount"`
	TotalDuration        int         `json:"totalDuration"`
	FirstCallObject      interface{} `json:"firstCallObject"`
	LastCallObject       interface{} `json:"lastCallObject"`
}

type SalesLead struct {
	L1               string    `bson:"L1"`
	L2L3             string    `bson:"L2/L3"`
	DateOfEnrollment time.Time `bson:"Date of Enrollment"`
	StudentName      string    `bson:"Student Name"`
	Source           string    `bson:"Source"`
	Year             string    `bson:"Year"`
}

type YearSales struct {
	ID   string `bson:"_id"`
	L1   int    `bson:"L1"`
	L2L3 int    `bson:"L2L3"`
}

type AdvisingController struct{}
type crmLeadsController struct{}
type ClientLeadsController struct{}
type DialerLeadsController struct{}
type Attendees struct{}

type staffLeadSets struct {
	advisingSet      map[string]struct{}
	crmSet           map[string]struct{}
	dialerSet        map[string]struct{}
	officeKnownSet   map[string]struct{}
	crmWebNewCount   int64
	crmTotalNewCount int64
}

type callBlockAcc struct {
	totalCount int
	nonZero    int
	zero       int
	totalDur   int
	hasCalls   bool
	firstTS    time.Time
	lastTS     time.Time
	firstRaw   bson.Raw
	lastRaw    bson.Raw
}

type attendeeStats struct {
	attendees    int
	intrested    int
	registration int
}

type staffMatcher struct {
	name      string
	lowerName string
	re        *regexp.Regexp
}

type staffCallBlocks struct {
	dialer  callBlockAcc
	crm     callBlockAcc
	advisor callBlockAcc
	office  callBlockAcc
}

type staffDailyBuckets struct {
	dialer  []EveryDayReport
	crm     []EveryDayReport
	advisor []EveryDayReport
	office  []EveryDayReport
}

const maxConcurrentDBQueries = 3

func GetCombineReport(c *fiber.Ctx) error {
	fromDateStr := c.Query("fromDate")
	toDateStr := c.Query("toDate")

	startOfDay, endOfDay, err := utils.ParseDateRange(fromDateStr, toDateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid date format. Use YYYY-MM-DD"})
	}

	fmt.Println("🕐 Start:", startOfDay)
	fmt.Println("🕐 End:", endOfDay)

	limit, page := parsePaginationParams(c)
	empFilter := c.Query("employeeId")

<<<<<<< HEAD
	limit := 0
	if limitParam := c.Query("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 {
			limit = l
		}
	}
	page := 1
	if pageParam := c.Query("page"); pageParam != "" {
		if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
			page = p
		}
	}
	if limit > 0 {
		cacheKey = fmt.Sprintf("%s:p%d:l%d", cacheKey, page, limit)
	}

	staffCollection := config.GetCollection("ZoomDB", "staffs")
	callLogsCollection := config.GetCollection("ZoomDB", "calllogs")
	avyuktaCallCallection := config.GetCollection("ZoomDB", "avyuktacalls")
	crmleadsCollection := config.GetCollection("ZoomDB", "crmleads")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Step 1: Create find options
	findOptions := options.Find().SetProjection(bson.M{
		"_id":        0,
		"employeeId": 1,
		"name":       1,
		"branch":     1,
		"profile":    1,
		"device":     1,
	})

	filter := bson.M{
		"role": bson.M{"$ne": "block"},
	}
	if empID := c.Query("employeeId"); empID != "" {
		filter["employeeId"] = empID
	}

	totalInCollection, _ := staffCollection.CountDocuments(ctx, bson.M{})
	fmt.Printf("🔍 Total docs in 'staffs' collection: %d\n", totalInCollection)

	cursor, err := staffCollection.Find(ctx, filter, findOptions)
=======
	ctx := context.Background()
>>>>>>> 18fe215b016abdeae70cd0fc8a955a21a3b6bb4b

	staffList, totalStaff, err := fetchStaffChunk(ctx, empFilter, page, limit)
	if err != nil {
		fmt.Println("❌ Error fetching staff:", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch staff: " + err.Error()})
	}

	if limit > 0 {
		setPaginationHeaders(c, totalStaff, page, limit)
		fmt.Printf("📦 Serving chunk page=%d, limit=%d: %d staff (total: %d)\n", page, limit, len(staffList), totalStaff)
	}

	if len(staffList) == 0 {
		return c.JSON([]StaffReport{})
	}

	empIDs, staffNames, deviceByEmp := extractStaffKeys(staffList)
	matchers := buildStaffMatchers(staffNames)

	var (
		leadMap     map[string]*staffLeadSets
		callBlocks  map[string]*staffCallBlocks
		avyuktaMap  map[string]*callBlockAcc
		attRange    map[string]attendeeStats
		attTotal    map[string]attendeeStats
		salesMap    map[string]map[string]int
		crmSalesMap map[string]map[string]int
		ovMap       map[string]int64
		yearSaleMap map[string]map[string]map[string]int
		tovMap      map[string]int64
	)

	errCh := make(chan error, 8)
	sem := make(chan struct{}, maxConcurrentDBQueries)
	var wg sync.WaitGroup

	// Pipeline 1: Fetch lead sets for this chunk, then stream calllogs once in a single pass.
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("overall lead+calllogs", errCh)

		var lErr error
		leadMap, lErr = fetchLeadDataForChunk(ctx, empIDs, sem)
		if lErr != nil {
			errCh <- lErr
			return
		}

		sem <- struct{}{}
		defer func() { <-sem }()
		var cErr error
		callBlocks, cErr = fetchOverallCallLogsForChunk(ctx, empIDs, deviceByEmp, leadMap, startOfDay, endOfDay)
		if cErr != nil {
			errCh <- cErr
		}
	}()

	// Pipeline 2: Avyukta calls for this chunk (by employeeid + call_date)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("overall avyukta", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var aErr error
		avyuktaMap, aErr = fetchOverallAvyuktaForChunk(ctx, empIDs, startOfDay, endOfDay)
		if aErr != nil {
			errCh <- aErr
		}
	}()

	// Pipeline 3: Attendees range & all-time sums
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("overall attendees", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var aErr error
		attRange, attTotal, aErr = fetchAttendeeStatsForTeams(ctx, staffNames, startOfDay, endOfDay)
		if aErr != nil {
			errCh <- aErr
		}
	}()

	// Pipeline 4: Date-range sales, CRM sales, and OV
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("overall sales range", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var sErr error
		salesMap, crmSalesMap, ovMap, sErr = fetchSalesMetricsForRange(ctx, matchers, startOfDay, endOfDay)
		if sErr != nil {
			errCh <- sErr
		}
	}()

	// Pipeline 5: Yearly sales summary (1 aggregation instead of N full scans)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("overall sales year", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var yErr error
		yearSaleMap, yErr = fetchSalesReportByYearForStaff(ctx, matchers)
		if yErr != nil {
			errCh <- yErr
		}
	}()

	// Pipeline 6: Office visits count
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("overall office visits", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var oErr error
		tovMap, oErr = fetchTotalOfficeVisitsForStaff(ctx, matchers, startOfDay, endOfDay)
		if oErr != nil {
			errCh <- oErr
		}
	}()

	wg.Wait()
	close(errCh)

	if firstErr := <-errCh; firstErr != nil {
		fmt.Println("❌ Error building overall report:", firstErr)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to build report: " + firstErr.Error()})
	}

	finalReport := make([]StaffReport, len(staffList))
	for i, s := range staffList {
		leads := leadMap[s.EmployeeID]
		var crmLeadCount, totalCrmLeadCount int64
		if leads != nil {
			crmLeadCount = leads.crmWebNewCount
			totalCrmLeadCount = leads.crmTotalNewCount
		}

		blocks := callBlocks[s.EmployeeID]
		var dilerBlock, crmBlock, advisorBlock, officeBlock ReportBlock
		if blocks != nil {
			dilerBlock = blocks.dialer.toReportBlock()
			crmBlock = blocks.crm.toReportBlock()
			advisorBlock = blocks.advisor.toReportBlock()
			if s.Device {
				officeBlock = blocks.office.toReportBlock()
			}
		}

		var avyuktaBlock ReportBlock
		if avAcc := avyuktaMap[s.EmployeeID]; avAcc != nil {
			avyuktaBlock = avAcc.toReportBlock()
		}

		finalReport[i] = StaffReport{
			Name:              s.Name,
			Branch:            s.Branch,
			EmployeeID:        s.EmployeeID,
			Profile:           s.Profile,
			Device:            s.Device,
			Attendee:          attRange[s.Name].attendees,
			TotalAttendee:     attTotal[s.Name].attendees,
			Sales:             ensureSalesMap(salesMap[s.Name]),
			YearSale:          ensureYearSalesMap(yearSaleMap[s.Name]),
			CRMSales:          ensureSalesMap(crmSalesMap[s.Name]),
			CRMLeadsCount:     crmLeadCount,
			TotalCrmLeadCount: totalCrmLeadCount,
			Ov:                ovMap[s.Name],
			Tov:               tovMap[s.Name],
			DilerReport:       dilerBlock,
			CRMReport:         crmBlock,
			AdvisorReport:     advisorBlock,
			AvyuktaReport:     avyuktaBlock,
			OfficePhoneReport: officeBlock,
		}
	}

	sortFinalStaffReports(finalReport)
	return c.JSON(finalReport)
}

func DayByReportEveryStaff(c *fiber.Ctx) error {
	fromDateStr := c.Query("fromDate")
	toDateStr := c.Query("toDate")

	startOfDay, endOfDay, err := utils.ParseDateRange(fromDateStr, toDateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid date format. Use YYYY-MM-DD"})
	}

	fmt.Println("🕐 Start:", startOfDay)
	fmt.Println("🕐 End:", endOfDay)

	limit, page := parsePaginationParams(c)
	empFilter := c.Query("employeeId")

	ctx := context.Background()

	staffList, totalStaff, err := fetchStaffChunk(ctx, empFilter, page, limit)
	if err != nil {
		fmt.Println("❌ Error fetching staff:", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch staff: " + err.Error()})
	}

	if limit > 0 {
		setPaginationHeaders(c, totalStaff, page, limit)
		fmt.Printf("📦 Serving daily chunk page=%d, limit=%d: %d staff (total: %d)\n", page, limit, len(staffList), totalStaff)
	}

	if len(staffList) == 0 {
		return c.JSON([]StaffDailyReport{})
	}

	empIDs, staffNames, deviceByEmp := extractStaffKeys(staffList)
	matchers := buildStaffMatchers(staffNames)
	dates, dateIdx := buildDateBuckets(startOfDay, endOfDay)

	var (
		leadMap            map[string]*staffLeadSets
		dailyCallMap       map[string]*staffDailyBuckets
		callLogCountMap    map[string]int64
		avyuktaDailyByName map[string][]EveryDayReport
		avyuktaCountByName map[string]int64
		attRange           map[string]attendeeStats
		attTotal           map[string]attendeeStats
		salesMap           map[string]map[string]int
		crmSalesMap        map[string]map[string]int
		ovMap              map[string]int64
		yearSaleMap        map[string]map[string]map[string]int
		tovMap             map[string]int64
	)

	errCh := make(chan error, 8)
	sem := make(chan struct{}, maxConcurrentDBQueries)
	var wg sync.WaitGroup

	// Pipeline 1: Fetch lead sets, then stream calllogs once for all 4 daily buckets + callCount part 1
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("daily lead+calllogs", errCh)

		var lErr error
		leadMap, lErr = fetchLeadDataForChunk(ctx, empIDs, sem)
		if lErr != nil {
			errCh <- lErr
			return
		}

		sem <- struct{}{}
		defer func() { <-sem }()
		var cErr error
		dailyCallMap, callLogCountMap, cErr = fetchDailyCallLogsForChunk(
			ctx, empIDs, deviceByEmp, leadMap, startOfDay, endOfDay, dates, dateIdx,
		)
		if cErr != nil {
			errCh <- cErr
		}
	}()

	// Pipeline 2: Avyukta daily summary (by full_name + call_date) + count (by full_name + createdAt)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("daily avyukta", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var aErr error
		avyuktaDailyByName, avyuktaCountByName, aErr = fetchDailyAvyuktaForChunk(
			ctx, staffNames, startOfDay, endOfDay, dates, dateIdx,
		)
		if aErr != nil {
			errCh <- aErr
		}
	}()

	// Pipeline 3: Attendees range & all-time sums (Attendees, Intrested, Registration)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("daily attendees", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var aErr error
		attRange, attTotal, aErr = fetchAttendeeStatsForTeams(ctx, staffNames, startOfDay, endOfDay)
		if aErr != nil {
			errCh <- aErr
		}
	}()

	// Pipeline 4: Date-range sales, CRM sales, and OV
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("daily sales range", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var sErr error
		salesMap, crmSalesMap, ovMap, sErr = fetchSalesMetricsForRange(ctx, matchers, startOfDay, endOfDay)
		if sErr != nil {
			errCh <- sErr
		}
	}()

	// Pipeline 5: Yearly sales summary
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("daily sales year", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var yErr error
		yearSaleMap, yErr = fetchSalesReportByYearForStaff(ctx, matchers)
		if yErr != nil {
			errCh <- yErr
		}
	}()

	// Pipeline 6: Office visits count
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("daily office visits", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		var oErr error
		tovMap, oErr = fetchTotalOfficeVisitsForStaff(ctx, matchers, startOfDay, endOfDay)
		if oErr != nil {
			errCh <- oErr
		}
	}()

	wg.Wait()
	close(errCh)

	if firstErr := <-errCh; firstErr != nil {
		fmt.Println("❌ Error building daily report:", firstErr)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to build daily report: " + firstErr.Error()})
	}

	finalReport := make([]StaffDailyReport, len(staffList))
	for i, s := range staffList {
		leads := leadMap[s.EmployeeID]
		var crmLeadCount, totalCrmLeadCount int64
		if leads != nil {
			crmLeadCount = leads.crmWebNewCount
			totalCrmLeadCount = leads.crmTotalNewCount
		}

		buckets := dailyCallMap[s.EmployeeID]
		var dilerDaily, crmDaily, advisorDaily, officeDaily []EveryDayReport
		if buckets != nil {
			dilerDaily = buckets.dialer
			crmDaily = buckets.crm
			advisorDaily = buckets.advisor
			officeDaily = buckets.office
		} else {
			dilerDaily = makeEmptyDailySlice(dates)
			crmDaily = makeEmptyDailySlice(dates)
			advisorDaily = makeEmptyDailySlice(dates)
			if s.Device {
				officeDaily = makeEmptyDailySlice(dates)
			} else {
				officeDaily = []EveryDayReport{}
			}
		}

		avyuktaDaily := avyuktaDailyByName[s.Name]
		if avyuktaDaily == nil {
			avyuktaDaily = makeEmptyDailySlice(dates)
		}

		rAtt := attRange[s.Name]
		tAtt := attTotal[s.Name]

		finalReport[i] = StaffDailyReport{
			Name:              s.Name,
			Branch:            s.Branch,
			EmployeeID:        s.EmployeeID,
			Profile:           s.Profile,
			Device:            s.Device,
			CallCount:         callLogCountMap[s.EmployeeID] + avyuktaCountByName[s.Name],
			Attendee:          rAtt.attendees,
			TotalAttendee:     tAtt.attendees,
			Registration:      rAtt.registration,
			TotalRegistration: tAtt.registration,
			Intrested:         rAtt.intrested,
			TotalIntrested:    tAtt.intrested,
			Sales:             ensureSalesMap(salesMap[s.Name]),
			YearSale:          ensureYearSalesMap(yearSaleMap[s.Name]),
			CRMSales:          ensureSalesMap(crmSalesMap[s.Name]),
			CRMLeadsCount:     crmLeadCount,
			TotalCrmLeadCount: totalCrmLeadCount,
			Ov:                ovMap[s.Name],
			Tov:               tovMap[s.Name],
			DilerReport:       dilerDaily,
			CRMReport:         crmDaily,
			AdvisorReport:     advisorDaily,
			AvyuktaReport:     avyuktaDaily,
			OfficePhoneReport: officeDaily,
		}
	}

	sortFinalDailyReports(finalReport)
	return c.JSON(finalReport)
}

func recoverGoroutine(label string, errCh chan<- error) {
	if r := recover(); r != nil {
		fmt.Printf("❌ Panic recovered in %s: %v\n%s\n", label, r, debug.Stack())
		select {
		case errCh <- fmt.Errorf("%s panic: %v", label, r):
		default:
		}
	}
}

func parsePaginationParams(c *fiber.Ctx) (limit int, page int) {
	page = 1
	if limitParam := c.Query("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 {
			limit = l
		}
	}
	if pageParam := c.Query("page"); pageParam != "" {
		if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
			page = p
		}
	}
	return limit, page
}

<<<<<<< HEAD
	staffCollection := config.GetCollection("ZoomDB", "staffs")
	callLogsCollection := config.GetCollection("ZoomDB", "calllogs")
	avyuktaCallLogs := config.GetCollection("ZoomDB", "avyuktacalls")
	crmleadsCollection := config.GetCollection("ZoomDB", "crmleads")
=======
func setPaginationHeaders(c *fiber.Ctx, totalStaff, page, limit int) {
	c.Set("X-Total-Staff", strconv.Itoa(totalStaff))
	c.Set("X-Current-Page", strconv.Itoa(page))
	c.Set("X-Total-Pages", strconv.Itoa((totalStaff+limit-1)/limit))
	c.Set("X-Chunk-Size", strconv.Itoa(limit))
}
>>>>>>> 18fe215b016abdeae70cd0fc8a955a21a3b6bb4b

func fetchStaffChunk(ctx context.Context, empFilter string, page, limit int) ([]models.Staff, int, error) {
	staffCollection := config.GetCollection("ZoomDB", "staffs")

	totalInCollection, _ := staffCollection.EstimatedDocumentCount(ctx)
	fmt.Printf("🔍 Approx docs in 'staffs' collection: %d\n", totalInCollection)

	findOptions := options.Find().SetProjection(bson.M{
		"_id":        0,
		"employeeId": 1,
		"name":       1,
		"branch":     1,
		"profile":    1,
		"device":     1,
	})

	filter := bson.M{
		"role": bson.M{"$ne": "block"},
	}
	if empFilter != "" {
		filter["employeeId"] = empFilter
	}

	cursor, err := staffCollection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var staffList []models.Staff
	if err := cursor.All(ctx, &staffList); err != nil {
		return nil, 0, err
	}

	fmt.Printf("👥 Matched %d staff members for report\n", len(staffList))

	// Deterministic ordering across chunked pages
	sort.SliceStable(staffList, func(i, j int) bool {
		if staffList[i].Branch != staffList[j].Branch {
			return staffList[i].Branch < staffList[j].Branch
		}
		if staffList[i].Name != staffList[j].Name {
			return staffList[i].Name < staffList[j].Name
		}
		return staffList[i].EmployeeID < staffList[j].EmployeeID
	})

	totalStaff := len(staffList)
	if limit > 0 {
		skip := (page - 1) * limit
		if skip < totalStaff {
			end := skip + limit
			if end > totalStaff {
				end = totalStaff
			}
			staffList = staffList[skip:end]
		} else {
			staffList = []models.Staff{}
		}
	}

	return staffList, totalStaff, nil
}

func extractStaffKeys(staffList []models.Staff) ([]string, []string, map[string]bool) {
	empSeen := make(map[string]struct{}, len(staffList))
	nameSeen := make(map[string]struct{}, len(staffList))
	empIDs := make([]string, 0, len(staffList))
	staffNames := make([]string, 0, len(staffList))
	deviceByEmp := make(map[string]bool, len(staffList))

	for _, s := range staffList {
		if s.EmployeeID != "" {
			if _, ok := empSeen[s.EmployeeID]; !ok {
				empSeen[s.EmployeeID] = struct{}{}
				empIDs = append(empIDs, s.EmployeeID)
			}
			if s.Device {
				deviceByEmp[s.EmployeeID] = true
			}
		}
		if s.Name != "" {
			if _, ok := nameSeen[s.Name]; !ok {
				nameSeen[s.Name] = struct{}{}
				staffNames = append(staffNames, s.Name)
			}
		}
	}

	return empIDs, staffNames, deviceByEmp
}

func buildStaffMatchers(names []string) []staffMatcher {
	matchers := make([]staffMatcher, 0, len(names))
	for _, name := range names {
		lower := strings.ToLower(strings.TrimSpace(name))
		var re *regexp.Regexp
		if name != "" {
			compiled, err := regexp.Compile("(?i)" + name)
			if err == nil {
				re = compiled
			}
		}
		matchers = append(matchers, staffMatcher{
			name:      name,
			lowerName: lower,
			re:        re,
		})
	}
	return matchers
}

func (m staffMatcher) matches(value string) bool {
	if m.lowerName == "" || value == "" {
		return false
	}
	if m.re != nil {
		return m.re.MatchString(value)
	}
	return strings.Contains(strings.ToLower(value), m.lowerName)
}

func (m staffMatcher) containsLower(value string) bool {
	if m.lowerName == "" || value == "" {
		return false
	}
	return strings.Contains(strings.ToLower(value), m.lowerName)
}

func fetchLeadDataForChunk(ctx context.Context, empIDs []string, sem chan struct{}) (map[string]*staffLeadSets, error) {
	leadMap := make(map[string]*staffLeadSets, len(empIDs))
	for _, empID := range empIDs {
		leadMap[empID] = &staffLeadSets{
			advisingSet:    make(map[string]struct{}),
			crmSet:         make(map[string]struct{}),
			dialerSet:      make(map[string]struct{}),
			officeKnownSet: make(map[string]struct{}),
		}
	}

	if len(empIDs) == 0 {
		return leadMap, nil
	}

	var (
		advisingPerEmp = make(map[string]map[string]struct{}, len(empIDs))
		crmPerEmp      = make(map[string]map[string]struct{}, len(empIDs))
		clientPerEmp   = make(map[string]map[string]struct{}, len(empIDs))
		dialerPerEmp   = make(map[string]map[string]struct{}, len(empIDs))
		crmWebCounts   = make(map[string]int64, len(empIDs))
		crmTotalCounts = make(map[string]int64, len(empIDs))
	)

	errCh := make(chan error, 4)
	var wg sync.WaitGroup

	// 1. Advising leads
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("advisingleads", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		coll := config.GetCollection("ZoomDB", "advisingleads")
		cursor, err := coll.Find(
			ctx,
			bson.M{"employeeid": bson.M{"$in": empIDs}},
			options.Find().
				SetProjection(bson.M{"_id": 0, "employeeid": 1, "phone1": 1, "phone2": 1, "phone3": 1, "phone4": 1}).
				SetBatchSize(2000),
		)
		if err != nil {
			errCh <- fmt.Errorf("advisingleads find: %w", err)
			return
		}
		defer cursor.Close(ctx)

		fields := []string{"phone1", "phone2", "phone3", "phone4"}
		for cursor.Next(ctx) {
			raw := cursor.Current
			empID, ok := raw.Lookup("employeeid").StringValueOK()
			if !ok || empID == "" {
				continue
			}
			set := ensureSet(advisingPerEmp, empID)
			for _, f := range fields {
				if val, ok := raw.Lookup(f).StringValueOK(); ok && val != "" {
					set[val] = struct{}{}
				}
			}
		}
		if err := cursor.Err(); err != nil {
			errCh <- fmt.Errorf("advisingleads cursor: %w", err)
		}
	}()

	// 2. CRM leads (numbers + web/total new lead counts in one pass)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("crmleads", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		queryKeys := make([]interface{}, 0, len(empIDs))
		intToEmpIDs := make(map[int64][]string, len(empIDs))
		strToEmpID := make(map[string]string, len(empIDs))

		for _, empID := range empIDs {
			if parsed, err := strconv.ParseInt(empID, 10, 64); err == nil {
				if _, exists := intToEmpIDs[parsed]; !exists {
					queryKeys = append(queryKeys, parsed)
				}
				intToEmpIDs[parsed] = append(intToEmpIDs[parsed], empID)
			} else {
				queryKeys = append(queryKeys, empID)
				strToEmpID[empID] = empID
			}
		}

		if len(queryKeys) == 0 {
			return
		}

		coll := config.GetCollection("ZoomDB", "crmleads")
		cursor, err := coll.Find(
			ctx,
			bson.M{"employeeid": bson.M{"$in": queryKeys}},
			options.Find().
				SetProjection(bson.M{
					"_id":          0,
					"employeeid":   1,
					"mobile":       1,
					"home phone":   1,
					"phone number": 1,
					"lead":         1,
					"lead source":  1,
				}).
				SetBatchSize(2000),
		)
		if err != nil {
			errCh <- fmt.Errorf("crmleads find: %w", err)
			return
		}
		defer cursor.Close(ctx)

		phoneFields := []string{"mobile", "home phone", "phone number"}
		for cursor.Next(ctx) {
			raw := cursor.Current
			var matchedEmpIDs []string

			empRV := raw.Lookup("employeeid")
			if intID, ok := rawInt64Value(empRV); ok {
				matchedEmpIDs = intToEmpIDs[intID]
			} else if strID, ok := empRV.StringValueOK(); ok {
				if mapped, exists := strToEmpID[strID]; exists {
					matchedEmpIDs = []string{mapped}
				}
			}
			if len(matchedEmpIDs) == 0 {
				continue
			}

			leadVal, _ := raw.Lookup("lead").StringValueOK()
			leadSourceVal, _ := raw.Lookup("lead source").StringValueOK()
			isNew := leadVal == "new"
			isWeb := isNew && strings.Contains(strings.ToLower(leadSourceVal), "web")

			for _, empID := range matchedEmpIDs {
				set := ensureSet(crmPerEmp, empID)
				for _, f := range phoneFields {
					if numStr := rawPhoneValue(raw.Lookup(f)); numStr != "" {
						set[numStr] = struct{}{}
					}
				}
				if isNew {
					crmTotalCounts[empID]++
					if isWeb {
						crmWebCounts[empID]++
					}
				}
			}
		}
		if err := cursor.Err(); err != nil {
			errCh <- fmt.Errorf("crmleads cursor: %w", err)
		}
	}()

	// 3. Client / Zoom leads
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("clients", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		coll := config.GetCollection("ZoomDB", "clients")
		cursor, err := coll.Find(
			ctx,
			bson.M{"employeeId": bson.M{"$in": empIDs}},
			options.Find().
				SetProjection(bson.M{"_id": 0, "employeeId": 1, "follow_up": 1, "parentNumber": 1, "number": 1}).
				SetBatchSize(2000),
		)
		if err != nil {
			errCh <- fmt.Errorf("clients find: %w", err)
			return
		}
		defer cursor.Close(ctx)

		fields := []string{"follow_up", "parentNumber", "number"}
		for cursor.Next(ctx) {
			raw := cursor.Current
			empID, ok := raw.Lookup("employeeId").StringValueOK()
			if !ok || empID == "" {
				continue
			}
			set := ensureSet(clientPerEmp, empID)
			for _, f := range fields {
				if numStr := rawPhoneValue(raw.Lookup(f)); numStr != "" {
					set[numStr] = struct{}{}
				}
			}
		}
		if err := cursor.Err(); err != nil {
			errCh <- fmt.Errorf("clients cursor: %w", err)
		}
	}()

	// 4. Dialer leads
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverGoroutine("dialerleads", errCh)
		sem <- struct{}{}
		defer func() { <-sem }()

		coll := config.GetCollection("ZoomDB", "dialerleads")
		cursor, err := coll.Find(
			ctx,
			bson.M{"employeeid": bson.M{"$in": empIDs}},
			options.Find().
				SetProjection(bson.M{"_id": 0, "employeeid": 1, "mobile": 1, "home phone": 1, "phone number": 1}).
				SetBatchSize(2000),
		)
		if err != nil {
			errCh <- fmt.Errorf("dialerleads find: %w", err)
			return
		}
		defer cursor.Close(ctx)

		fields := []string{"mobile", "home phone", "phone number"}
		for cursor.Next(ctx) {
			raw := cursor.Current
			empID, ok := raw.Lookup("employeeid").StringValueOK()
			if !ok || empID == "" {
				continue
			}
			set := ensureSet(dialerPerEmp, empID)
			for _, f := range fields {
				if numStr := rawDialerPhoneValue(raw.Lookup(f)); numStr != "" {
					set[numStr] = struct{}{}
				}
			}
		}
		if err := cursor.Err(); err != nil {
			errCh <- fmt.Errorf("dialerleads cursor: %w", err)
		}
	}()

	wg.Wait()
	close(errCh)

	if firstErr := <-errCh; firstErr != nil {
		return nil, firstErr
	}

	for _, empID := range empIDs {
		entry := leadMap[empID]
		entry.crmWebNewCount = crmWebCounts[empID]
		entry.crmTotalNewCount = crmTotalCounts[empID]

		for num := range advisingPerEmp[empID] {
			entry.advisingSet[num] = struct{}{}
			entry.officeKnownSet[num] = struct{}{}
		}
		for num := range crmPerEmp[empID] {
			entry.crmSet[num] = struct{}{}
			entry.officeKnownSet[num] = struct{}{}
		}
		for num := range clientPerEmp[empID] {
			entry.dialerSet[num] = struct{}{}
			entry.officeKnownSet[num] = struct{}{}
		}
		for num := range dialerPerEmp[empID] {
			entry.dialerSet[num] = struct{}{}
			entry.officeKnownSet[num] = struct{}{}
		}
	}

	return leadMap, nil
}

func fetchOverallCallLogsForChunk(
	ctx context.Context,
	empIDs []string,
	deviceByEmp map[string]bool,
	leadMap map[string]*staffLeadSets,
	start, end time.Time,
) (map[string]*staffCallBlocks, error) {
	blocks := make(map[string]*staffCallBlocks, len(empIDs))
	for _, empID := range empIDs {
		blocks[empID] = &staffCallBlocks{}
	}

	if len(empIDs) == 0 {
		return blocks, nil
	}

	callLogsCollection := config.GetCollection("ZoomDB", "calllogs")
	filter := bson.M{
		"employeeId": bson.M{"$in": empIDs},
		"timestamp": bson.M{
			"$gte": start,
			"$lte": end,
		},
	}

	cursor, err := callLogsCollection.Find(ctx, filter, options.Find().SetBatchSize(2000))
	if err != nil {
		return nil, fmt.Errorf("calllogs find: %w", err)
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		raw := cursor.Current
		empID, ok := raw.Lookup("employeeId").StringValueOK()
		if !ok {
			continue
		}
		leads := leadMap[empID]
		if leads == nil {
			continue
		}
		blk := blocks[empID]
		if blk == nil {
			continue
		}

		phone, _ := raw.Lookup("phoneNumber").StringValueOK()
		ts, _ := raw.Lookup("timestamp").TimeOK()
		dur := rawIntDuration(raw.Lookup("duration"))

		if _, exists := leads.dialerSet[phone]; exists {
			blk.dialer.addCall(ts, dur, true, raw)
		}
		if _, exists := leads.crmSet[phone]; exists {
			blk.crm.addCall(ts, dur, true, raw)
		}
		if _, exists := leads.advisingSet[phone]; exists {
			blk.advisor.addCall(ts, dur, true, raw)
		}
		if deviceByEmp[empID] {
			if _, known := leads.officeKnownSet[phone]; !known {
				blk.office.addCall(ts, dur, true, raw)
			}
		}
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("calllogs cursor: %w", err)
	}

	return blocks, nil
}

func fetchDailyCallLogsForChunk(
	ctx context.Context,
	empIDs []string,
	deviceByEmp map[string]bool,
	leadMap map[string]*staffLeadSets,
	start, end time.Time,
	dates []string,
	dateIdx map[string]int,
) (map[string]*staffDailyBuckets, map[string]int64, error) {
	dailyMap := make(map[string]*staffDailyBuckets, len(empIDs))
	countMap := make(map[string]int64, len(empIDs))

	for _, empID := range empIDs {
		officeSlice := []EveryDayReport{}
		if deviceByEmp[empID] {
			officeSlice = makeEmptyDailySlice(dates)
		}
		dailyMap[empID] = &staffDailyBuckets{
			dialer:  makeEmptyDailySlice(dates),
			crm:     makeEmptyDailySlice(dates),
			advisor: makeEmptyDailySlice(dates),
			office:  officeSlice,
		}
	}

	if len(empIDs) == 0 {
		return dailyMap, countMap, nil
	}

	callLogsCollection := config.GetCollection("ZoomDB", "calllogs")
	filter := bson.M{
		"employeeId": bson.M{"$in": empIDs},
		"timestamp": bson.M{
			"$gte": start,
			"$lte": end,
		},
	}

	cursor, err := callLogsCollection.Find(
		ctx,
		filter,
		options.Find().
			SetProjection(bson.M{"_id": 0, "employeeId": 1, "phoneNumber": 1, "duration": 1, "timestamp": 1}).
			SetBatchSize(2000),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("daily calllogs find: %w", err)
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		raw := cursor.Current
		empID, ok := raw.Lookup("employeeId").StringValueOK()
		if !ok {
			continue
		}
		leads := leadMap[empID]
		buckets := dailyMap[empID]
		if leads == nil || buckets == nil {
			continue
		}

		phone, _ := raw.Lookup("phoneNumber").StringValueOK()
		ts, hasTS := raw.Lookup("timestamp").TimeOK()
		dur := rawIntDuration(raw.Lookup("duration"))

		hasDevice := deviceByEmp[empID]
		_, isKnown := leads.officeKnownSet[phone]
		if hasDevice || isKnown {
			countMap[empID]++
		}

		if !hasTS {
			continue
		}
		idx, ok := dateIdx[ts.UTC().Format("02-01-2006")]
		if !ok {
			continue
		}

		if _, exists := leads.dialerSet[phone]; exists {
			addDailyMetric(&buckets.dialer[idx], dur)
		}
		if _, exists := leads.crmSet[phone]; exists {
			addDailyMetric(&buckets.crm[idx], dur)
		}
		if _, exists := leads.advisingSet[phone]; exists {
			addDailyMetric(&buckets.advisor[idx], dur)
		}
		if hasDevice && !isKnown {
			addDailyMetric(&buckets.office[idx], dur)
		}
	}

	if err := cursor.Err(); err != nil {
		return nil, nil, fmt.Errorf("daily calllogs cursor: %w", err)
	}

	return dailyMap, countMap, nil
}

func fetchOverallAvyuktaForChunk(
	ctx context.Context,
	empIDs []string,
	start, end time.Time,
) (map[string]*callBlockAcc, error) {
	result := make(map[string]*callBlockAcc, len(empIDs))
	if len(empIDs) == 0 {
		return result, nil
	}

	avyuktaCollection := config.GetCollection("ZoomDB", "avyuktacalls")
	filter := bson.M{
		"employeeid": bson.M{"$in": empIDs},
		"call_date": bson.M{
			"$gte": start,
			"$lte": end,
		},
	}

	cursor, err := avyuktaCollection.Find(ctx, filter, options.Find().SetBatchSize(2000))
	if err != nil {
		return nil, fmt.Errorf("avyukta overall find: %w", err)
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		raw := cursor.Current
		empID, ok := raw.Lookup("employeeid").StringValueOK()
		if !ok || empID == "" {
			continue
		}

		acc := result[empID]
		if acc == nil {
			acc = &callBlockAcc{}
			result[empID] = acc
		}

		ts, _ := raw.Lookup("call_date").TimeOK()
		dur, hasDur := rawNumericInt(raw.Lookup("lenth_in_sec"))
		acc.addCall(ts, dur, hasDur, raw)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("avyukta overall cursor: %w", err)
	}

	return result, nil
}

func fetchDailyAvyuktaForChunk(
	ctx context.Context,
	staffNames []string,
	start, end time.Time,
	dates []string,
	dateIdx map[string]int,
) (map[string][]EveryDayReport, map[string]int64, error) {
	dailyMap := make(map[string][]EveryDayReport, len(staffNames))
	countMap := make(map[string]int64, len(staffNames))

	for _, name := range staffNames {
		dailyMap[name] = makeEmptyDailySlice(dates)
	}

	if len(staffNames) == 0 {
		return dailyMap, countMap, nil
	}

	avyuktaCollection := config.GetCollection("ZoomDB", "avyuktacalls")

	// 1. Daily talktime & call counts by full_name + call_date
	cursor, err := avyuktaCollection.Find(
		ctx,
		bson.M{
			"full_name": bson.M{"$in": staffNames},
			"call_date": bson.M{"$gte": start, "$lte": end},
		},
		options.Find().
			SetProjection(bson.M{"_id": 0, "full_name": 1, "call_date": 1, "lenth_in_sec": 1}).
			SetBatchSize(2000),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("avyukta daily find: %w", err)
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		raw := cursor.Current
		fullName, ok := raw.Lookup("full_name").StringValueOK()
		if !ok {
			continue
		}
		slice := dailyMap[fullName]
		if slice == nil {
			continue
		}
		ts, hasTS := raw.Lookup("call_date").TimeOK()
		if !hasTS {
			continue
		}
		idx, ok := dateIdx[ts.UTC().Format("02-01-2006")]
		if !ok {
			continue
		}
		dur, _ := rawNumericInt(raw.Lookup("lenth_in_sec"))
		addDailyMetric(&slice[idx], dur)
	}
	if err := cursor.Err(); err != nil {
		return nil, nil, fmt.Errorf("avyukta daily cursor: %w", err)
	}

	// 2. createdAt-based count used in StaffDailyReport.CallCount (matches getCallLogsCount)
	countPipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"full_name": bson.M{"$in": staffNames},
			"createdAt": bson.M{"$gte": start, "$lte": end},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$full_name",
			"count": bson.M{"$sum": 1},
		}}},
	}

	countCur, err := avyuktaCollection.Aggregate(ctx, countPipeline, options.Aggregate().SetAllowDiskUse(true))
	if err != nil {
		return nil, nil, fmt.Errorf("avyukta count aggregate: %w", err)
	}
	defer countCur.Close(ctx)

	type nameCount struct {
		ID    string `bson:"_id"`
		Count int64  `bson:"count"`
	}
	var counts []nameCount
	if err := countCur.All(ctx, &counts); err != nil {
		return nil, nil, fmt.Errorf("avyukta count decode: %w", err)
	}
	for _, row := range counts {
		countMap[row.ID] = row.Count
	}

	return dailyMap, countMap, nil
}

func fetchAttendeeStatsForTeams(
	ctx context.Context,
	staffNames []string,
	start, end time.Time,
) (map[string]attendeeStats, map[string]attendeeStats, error) {
	rangeMap := make(map[string]attendeeStats, len(staffNames))
	totalMap := make(map[string]attendeeStats, len(staffNames))

	if len(staffNames) == 0 {
		return rangeMap, totalMap, nil
	}

	collection := config.GetCollection("ZoomDB", "attendees")

	runAgg := func(matchFilter bson.D, target map[string]attendeeStats) error {
		pipeline := mongo.Pipeline{
			{{Key: "$match", Value: matchFilter}},
			{{Key: "$group", Value: bson.D{
				{Key: "_id", Value: "$Team"},
				{Key: "attendees", Value: bson.D{{Key: "$sum", Value: "$Attendees"}}},
				{Key: "intrested", Value: bson.D{{Key: "$sum", Value: "$Intrested"}}},
				{Key: "registration", Value: bson.D{{Key: "$sum", Value: "$Registration"}}},
			}}},
		}
<<<<<<< HEAD
	}

	// Generate all dates between start and end
	var fullResults []EveryDayReport
	for d := start; !d.After(end); d = d.Add(24 * time.Hour) {
		dateStr := d.Format("02-01-2006") // same format used in $dateToString
		// totalTime := resultMap[dateStr]
		data := resultMap[dateStr]
		fullResults = append(fullResults, EveryDayReport{
			Date:         dateStr,
			TotalTime:    data.TotalTime,
			TotalCount:   data.TotalCount,
			ConnectCount: data.ConnectCount,
		})
	}

	return fullResults, nil
}

func getAttendeeCounts(team string, start, end time.Time) (int, int) {
	collection := config.GetCollection("ZoomDB", "attendees")

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// --- Pipeline 1: Sum between start and end ---
	pipelineRange := mongo.Pipeline{
		{{"$match", bson.D{
			{"Team", team},
			{"Date", bson.D{
				{"$gte", start},
				{"$lte", end},
			}},
		}}},
		{{"$group", bson.D{
			{"_id", nil},
			{"total", bson.D{{"$sum", "$Attendees"}}},
		}}},
	}

	var rangeResult []bson.M
	rangeCur, _ := collection.Aggregate(ctx, pipelineRange)
	rangeCur.All(ctx, &rangeResult)

	var dateRangeAttendees int
	// if len(rangeResult) > 0 {
	// 	dateRangeAttendees = rangeResult[0]["total"].(int)
	// }

	if len(rangeResult) > 0 {
		switch v := rangeResult[0]["total"].(type) {
		case int32:
			dateRangeAttendees = int(v)
		case int64:
			dateRangeAttendees = int(v)
		case float64:
			dateRangeAttendees = int(v)
=======
		cursor, err := collection.Aggregate(ctx, pipeline, options.Aggregate().SetAllowDiskUse(true))
		if err != nil {
			return err
>>>>>>> 18fe215b016abdeae70cd0fc8a955a21a3b6bb4b
		}
		defer cursor.Close(ctx)

		var rows []bson.M
		if err := cursor.All(ctx, &rows); err != nil {
			return err
		}
<<<<<<< HEAD
	}

	return dateRangeAttendees, totalAttendees
}

func getIntrestedCounts(team string, start, end time.Time) (int, int) {
	collection := config.GetCollection("ZoomDB", "attendees")

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// --- Pipeline 1: Sum between start and end ---
	pipelineRange := mongo.Pipeline{
		{{"$match", bson.D{
			{"Team", team},
			{"Date", bson.D{
				{"$gte", start},
				{"$lte", end},
			}},
		}}},
		{{"$group", bson.D{
			{"_id", nil},
			{"total", bson.D{{"$sum", "$Intrested"}}},
		}}},
	}

	var rangeResult []bson.M
	rangeCur, _ := collection.Aggregate(ctx, pipelineRange)
	rangeCur.All(ctx, &rangeResult)

	var dateRangeIntrested int
	// if len(rangeResult) > 0 {
	// 	dateRangeAttendees = rangeResult[0]["total"].(int)
	// }

	if len(rangeResult) > 0 {
		switch v := rangeResult[0]["total"].(type) {
		case int32:
			dateRangeIntrested = int(v)
		case int64:
			dateRangeIntrested = int(v)
		case float64:
			dateRangeIntrested = int(v)
		}
	}

	// --- Pipeline 2: Sum all attendees for that team (no date filter) ---
	pipelineTotal := mongo.Pipeline{
		{{"$match", bson.D{
			{"Team", team},
		}}},
		{{"$group", bson.D{
			{"_id", nil},
			{"total", bson.D{{"$sum", "$Intrested"}}},
		}}},
	}

	var totalResult []bson.M
	totalCur, _ := collection.Aggregate(ctx, pipelineTotal)
	totalCur.All(ctx, &totalResult)

	var totalIntrested int
	// if len(totalResult) > 0 {
	// 	totalAttendees = totalResult[0]["total"].(int)
	// }

	if len(totalResult) > 0 {
		switch v := totalResult[0]["total"].(type) {
		case int32:
			totalIntrested = int(v)
		case int64:
			totalIntrested = int(v)
		case float64:
			totalIntrested = int(v)
		}
	}

	return dateRangeIntrested, totalIntrested
}

func getRegistrationCounts(team string, start, end time.Time) (int, int) {
	collection := config.GetCollection("ZoomDB", "attendees")

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// --- Pipeline 1: Sum between start and end ---
	pipelineRange := mongo.Pipeline{
		{{"$match", bson.D{
			{"Team", team},
			{"Date", bson.D{
				{"$gte", start},
				{"$lte", end},
			}},
		}}},
		{{"$group", bson.D{
			{"_id", nil},
			{"total", bson.D{{"$sum", "$Registration"}}},
		}}},
	}

	var rangeResult []bson.M
	rangeCur, _ := collection.Aggregate(ctx, pipelineRange)
	rangeCur.All(ctx, &rangeResult)

	var dateRangeRegistration int
	// if len(rangeResult) > 0 {
	// 	dateRangeAttendees = rangeResult[0]["total"].(int)
	// }

	if len(rangeResult) > 0 {
		switch v := rangeResult[0]["total"].(type) {
		case int32:
			dateRangeRegistration = int(v)
		case int64:
			dateRangeRegistration = int(v)
		case float64:
			dateRangeRegistration = int(v)
		}
	}

	// --- Pipeline 2: Sum all attendees for that team (no date filter) ---
	pipelineTotal := mongo.Pipeline{
		{{"$match", bson.D{
			{"Team", team},
		}}},
		{{"$group", bson.D{
			{"_id", nil},
			{"total", bson.D{{"$sum", "$Registration"}}},
		}}},
	}

	var totalResult []bson.M
	totalCur, _ := collection.Aggregate(ctx, pipelineTotal)
	totalCur.All(ctx, &totalResult)

	var totalRegistration int
	// if len(totalResult) > 0 {
	// 	totalAttendees = totalResult[0]["total"].(int)
	// }

	if len(totalResult) > 0 {
		switch v := totalResult[0]["total"].(type) {
		case int32:
			totalRegistration = int(v)
		case int64:
			totalRegistration = int(v)
		case float64:
			totalRegistration = int(v)
		}
	}

	return dateRangeRegistration, totalRegistration
}

func getSalesReport(name string, start, end time.Time) map[string]int {

	collection := config.GetCollection("ZoomDB", "salesleads")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// Date filter
	filter := bson.M{
		"Date of Enrollment": bson.M{
			"$gte": start,
			"$lte": end,
		},
		// Only documents where L1 or L2/L3 CONTAINS the name
		"$or": []bson.M{
			{"L1": bson.M{"$regex": name, "$options": "i"}},
			{"L2/L3": bson.M{"$regex": name, "$options": "i"}},
		},
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		fmt.Println("Error fetching:", err)
		return nil
	}
	defer cursor.Close(ctx)

	var results []SalesLead
	if err := cursor.All(ctx, &results); err != nil {
		fmt.Println("Decode error:", err)
		return nil
	}

	count := map[string]int{
		"L1":   0,
		"L2L3": 0,
	}

	for _, r := range results {

		// If L1 contains given name
		if strings.Contains(strings.ToLower(r.L1), strings.ToLower(name)) {
			count["L1"]++
		}

		// If L2/L3 contains given name
		if strings.Contains(strings.ToLower(r.L2L3), strings.ToLower(name)) {
			count["L2L3"]++
		}
	}

	return count
}

func getCallLogsCount(staffId string, staffName string, numberArray []string, device bool, start, end time.Time) (int64, error) {

	collection := config.GetCollection("ZoomDB", "calllogs")
	avyuktaCollection := config.GetCollection("ZoomDB", "avyuktacalls")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// ---------- First Query (based on device) ----------
	var filter1 bson.M

	if device {
		// All logs for staffId
		filter1 = bson.M{
			"employeeId": staffId,
			"timestamp": bson.M{
				"$gte": start,
				"$lte": end,
			},
		}
	} else {
		// Only selected numbers
		filter1 = bson.M{
			"employeeId": staffId,
			"phoneNumber": bson.M{
				"$in": numberArray,
			},
			"timestamp": bson.M{
				"$gte": start,
				"$lte": end,
			},
		}
	}

	count1, err := collection.CountDocuments(ctx, filter1)
	if err != nil {
		return 0, err
	}

	// ---------- Second Query (by staffName, independent) ----------
	filter2 := bson.M{
		"full_name": staffName,
		"createdAt": bson.M{
			"$gte": start,
			"$lte": end,
		},
	}

	count2, err := avyuktaCollection.CountDocuments(ctx, filter2)
	if err != nil {
		return 0, err
	}

	return count1 + count2, nil

}

func getCRMSalesReport(name string, start, end time.Time) map[string]int {

	collection := config.GetCollection("ZoomDB", "salesleads")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// ✅ STEP 1: DB filter me sirf NAME match karo (CRM mat lagao yaha)
	filter := bson.M{
		"Date of Enrollment": bson.M{
			"$gte": start,
			"$lte": end,
		},
		"$or": []bson.M{
			{
				"L1": bson.M{
					"$regex":   name,
					"$options": "i",
				},
			},
			{
				"L2/L3": bson.M{
					"$regex":   name,
					"$options": "i",
				},
			},
		},
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		fmt.Println("Error fetching:", err)
		return nil
	}
	defer cursor.Close(ctx)

	var results []SalesLead
	if err := cursor.All(ctx, &results); err != nil {
		fmt.Println("Decode error:", err)
		return nil
	}

	count := map[string]int{
		"L1":   0,
		"L2L3": 0,
	}

	// 🔥 HELPER FUNCTION (IMPORTANT)
	isValidCRMMatch := func(fullString string, name string) bool {

		if fullString == "" {
			return false
		}
		parts := strings.Split(fullString, "/")

		name = strings.ToLower(strings.TrimSpace(name))

		for _, part := range parts {
			p := strings.ToLower(strings.TrimSpace(part))

			// ✅ Check: name isi segment me ho
			if strings.Contains(p, name) {

				// ✅ Check: CRM bhi isi segment me ho
				if strings.Contains(p, "crm") {
					return true
				}

				// ❌ name mila but CRM nahi → reject
				return false
=======
		for _, r := range rows {
			team, _ := r["_id"].(string)
			if team == "" {
				continue
			}
			target[team] = attendeeStats{
				attendees:    anyToInt(r["attendees"]),
				intrested:    anyToInt(r["intrested"]),
				registration: anyToInt(r["registration"]),
>>>>>>> 18fe215b016abdeae70cd0fc8a955a21a3b6bb4b
			}
		}
		return nil
	}

	rangeMatch := bson.D{
		{Key: "Team", Value: bson.D{{Key: "$in", Value: staffNames}}},
		{Key: "Date", Value: bson.D{{Key: "$gte", Value: start}, {Key: "$lte", Value: end}}},
	}
	if err := runAgg(rangeMatch, rangeMap); err != nil {
		return nil, nil, fmt.Errorf("attendees range aggregate: %w", err)
	}

	totalMatch := bson.D{
		{Key: "Team", Value: bson.D{{Key: "$in", Value: staffNames}}},
	}
	if err := runAgg(totalMatch, totalMap); err != nil {
		return nil, nil, fmt.Errorf("attendees total aggregate: %w", err)
	}

	return rangeMap, totalMap, nil
}

func fetchSalesMetricsForRange(
	ctx context.Context,
	matchers []staffMatcher,
	start, end time.Time,
) (map[string]map[string]int, map[string]map[string]int, map[string]int64, error) {
	salesMap := make(map[string]map[string]int, len(matchers))
	crmSalesMap := make(map[string]map[string]int, len(matchers))
	ovMap := make(map[string]int64, len(matchers))

	for _, m := range matchers {
		salesMap[m.name] = map[string]int{"L1": 0, "L2L3": 0}
		crmSalesMap[m.name] = map[string]int{"L1": 0, "L2L3": 0}
	}

	if len(matchers) == 0 {
		return salesMap, crmSalesMap, ovMap, nil
	}

	collection := config.GetCollection("ZoomDB", "salesleads")

	cursor, err := collection.Find(
		ctx,
		bson.M{"Date of Enrollment": bson.M{"$gte": start, "$lte": end}},
		options.Find().
			SetProjection(bson.M{"_id": 0, "L1": 1, "L2/L3": 1}).
			SetBatchSize(2000),
	)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("salesleads range find: %w", err)
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		raw := cursor.Current
		l1, _ := raw.Lookup("L1").StringValueOK()
		l2l3, _ := raw.Lookup("L2/L3").StringValueOK()
		if l1 == "" && l2l3 == "" {
			continue
		}

		l2l3HasOV := strings.Contains(strings.ToLower(l2l3), "ov")
		for _, m := range matchers {
			if m.containsLower(l1) {
				salesMap[m.name]["L1"]++
			}
			if m.containsLower(l2l3) {
				salesMap[m.name]["L2L3"]++
			}
			if isValidCRMMatch(l1, m.name) {
				crmSalesMap[m.name]["L1"]++
			}
			if isValidCRMMatch(l2l3, m.name) {
				crmSalesMap[m.name]["L2L3"]++
			}
			if l2l3HasOV && m.matches(l2l3) {
				ovMap[m.name]++
			}
		}
	}

	if err := cursor.Err(); err != nil {
		return nil, nil, nil, fmt.Errorf("salesleads range cursor: %w", err)
	}

	return salesMap, crmSalesMap, ovMap, nil
}

func fetchSalesReportByYearForStaff(
	ctx context.Context,
	matchers []staffMatcher,
) (map[string]map[string]map[string]int, error) {
	result := make(map[string]map[string]map[string]int, len(matchers))
	for _, m := range matchers {
		result[m.name] = make(map[string]map[string]int)
	}

	if len(matchers) == 0 {
		return result, nil
	}

	collection := config.GetCollection("ZoomDB", "salesleads")

	// Single-pass aggregation across salesleads instead of N full-collection regex scans.
	pipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "year", Value: "$Year"},
				{Key: "l1", Value: "$L1"},
				{Key: "l2l3", Value: "$L2/L3"},
			}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline, options.Aggregate().SetAllowDiskUse(true))
	if err != nil {
		return nil, fmt.Errorf("salesleads year aggregate: %w", err)
	}
	defer cursor.Close(ctx)

	type yearComboRow struct {
		ID struct {
			Year interface{} `bson:"year"`
			L1   interface{} `bson:"l1"`
			L2L3 interface{} `bson:"l2l3"`
		} `bson:"_id"`
		Count int `bson:"count"`
	}

	var rows []yearComboRow
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("salesleads year decode: %w", err)
	}

	for _, row := range rows {
		l1 := ifaceToString(row.ID.L1)
		l2l3 := ifaceToString(row.ID.L2L3)
		if l1 == "" && l2l3 == "" {
			continue
		}
		yearKey := ifaceToString(row.ID.Year)
		for _, m := range matchers {
			l1Match := m.matches(l1)
			l2l3Match := m.matches(l2l3)
			if !l1Match && !l2l3Match {
				continue
			}
			staffYears := result[m.name]
			ym, exists := staffYears[yearKey]
			if !exists {
				ym = map[string]int{"L1": 0, "L2L3": 0}
				staffYears[yearKey] = ym
			}
			if l1Match {
				ym["L1"] += row.Count
			}
			if l2l3Match {
				ym["L2L3"] += row.Count
			}
		}
	}

	return result, nil
}

func fetchTotalOfficeVisitsForStaff(
	ctx context.Context,
	matchers []staffMatcher,
	start, end time.Time,
) (map[string]int64, error) {
	result := make(map[string]int64, len(matchers))
	if len(matchers) == 0 {
		return result, nil
	}

	collection := config.GetCollection("ZoomDB", "officevisits")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{
			{Key: "Date", Value: bson.D{{Key: "$gte", Value: start}, {Key: "$lte", Value: end}}},
		}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$Fixed For"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline, options.Aggregate().SetAllowDiskUse(true))
	if err != nil {
		return nil, fmt.Errorf("officevisits aggregate: %w", err)
	}
	defer cursor.Close(ctx)

	type visitGroup struct {
		FixedFor interface{} `bson:"_id"`
		Count    int64       `bson:"count"`
	}
	var rows []visitGroup
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("officevisits decode: %w", err)
	}

	for _, row := range rows {
		fixedFor := ifaceToString(row.FixedFor)
		if fixedFor == "" {
			continue
		}
		for _, m := range matchers {
			if m.matches(fixedFor) {
				result[m.name] += row.Count
			}
		}
	}

	return result, nil
}

func (a *callBlockAcc) addCall(ts time.Time, dur int, countDur bool, raw bson.Raw) {
	a.totalCount++
	if countDur {
		a.totalDur += dur
		if dur > 0 {
			a.nonZero++
		} else {
			a.zero++
		}
	}
	if !a.hasCalls {
		a.hasCalls = true
		a.firstTS = ts
		a.lastTS = ts
		a.firstRaw = append([]byte(nil), raw...)
		a.lastRaw = append([]byte(nil), raw...)
		return
	}
	if ts.Before(a.firstTS) {
		a.firstTS = ts
		a.firstRaw = append(a.firstRaw[:0], raw...)
	}
	if !ts.Before(a.lastTS) {
		a.lastTS = ts
		a.lastRaw = append(a.lastRaw[:0], raw...)
	}
}

func (a *callBlockAcc) toReportBlock() ReportBlock {
	if a == nil || a.totalCount == 0 {
		return ReportBlock{}
	}
	var firstObj interface{}
	if len(a.firstRaw) > 0 {
		var doc bson.M
		if err := bson.Unmarshal(a.firstRaw, &doc); err == nil {
			firstObj = doc
		}
	}
	var lastObj interface{}
	if len(a.lastRaw) > 0 {
		var doc bson.M
		if err := bson.Unmarshal(a.lastRaw, &doc); err == nil {
			lastObj = doc
		}
	}
	return ReportBlock{
		TotalCount:           a.totalCount,
		NonZeroDurationCount: a.nonZero,
		ZeroDurationCount:    a.zero,
		TotalDuration:        a.totalDur,
		FirstCallObject:      firstObj,
		LastCallObject:       lastObj,
	}
}

func buildDateBuckets(start, end time.Time) ([]string, map[string]int) {
	dates := make([]string, 0, 32)
	dateIdx := make(map[string]int, 32)
	for d := start; !d.After(end); d = d.Add(24 * time.Hour) {
		ds := d.UTC().Format("02-01-2006")
		if _, exists := dateIdx[ds]; !exists {
			dateIdx[ds] = len(dates)
			dates = append(dates, ds)
		}
	}
	return dates, dateIdx
}

func makeEmptyDailySlice(dates []string) []EveryDayReport {
	out := make([]EveryDayReport, len(dates))
	for i, ds := range dates {
		out[i] = EveryDayReport{Date: ds}
	}
	return out
}

func addDailyMetric(day *EveryDayReport, dur int) {
	day.TotalTime += dur
	day.TotalCount++
	if dur > 0 {
		day.ConnectCount++
	}
}

func ensureSet(m map[string]map[string]struct{}, key string) map[string]struct{} {
	s, ok := m[key]
	if !ok {
		s = make(map[string]struct{})
		m[key] = s
	}
	return s
}

func ensureSalesMap(m map[string]int) map[string]int {
	if m == nil {
		return map[string]int{"L1": 0, "L2L3": 0}
	}
	return m
}

func ensureYearSalesMap(m map[string]map[string]int) map[string]map[string]int {
	if m == nil {
		return map[string]map[string]int{}
	}
	return m
}

func rawIntDuration(rv bson.RawValue) int {
	if rv.Type == 0 || rv.Type == bsontype.Null {
		return 0
	}
	if s, ok := rv.StringValueOK(); ok {
		n, _ := strconv.Atoi(strings.TrimSpace(s))
		return n
	}
	if n, ok := rawNumericInt(rv); ok {
		return n
	}
	return 0
}

func rawNumericInt(rv bson.RawValue) (int, bool) {
	switch rv.Type {
	case bsontype.Int32:
		v, ok := rv.Int32OK()
		return int(v), ok
	case bsontype.Int64:
		v, ok := rv.Int64OK()
		return int(v), ok
	case bsontype.Double:
		v, ok := rv.DoubleOK()
		return int(v), ok
	default:
		return 0, false
	}
}

func rawInt64Value(rv bson.RawValue) (int64, bool) {
	switch rv.Type {
	case bsontype.Int32:
		v, ok := rv.Int32OK()
		return int64(v), ok
	case bsontype.Int64:
		return rv.Int64OK()
	case bsontype.Double:
		v, ok := rv.DoubleOK()
		return int64(v), ok
	default:
		return 0, false
	}
}

func rawPhoneValue(rv bson.RawValue) string {
	switch rv.Type {
	case bsontype.String:
		v, _ := rv.StringValueOK()
		return v
	case bsontype.Int32:
		v, _ := rv.Int32OK()
		return fmt.Sprintf("%d", v)
	case bsontype.Int64:
		v, _ := rv.Int64OK()
		return fmt.Sprintf("%d", v)
	case bsontype.Double:
		v, _ := rv.DoubleOK()
		return fmt.Sprintf("%.0f", v)
	default:
		return ""
	}
}

func rawDialerPhoneValue(rv bson.RawValue) string {
	switch rv.Type {
	case bsontype.String:
		v, _ := rv.StringValueOK()
		return v
	case bsontype.Int32:
		v, _ := rv.Int32OK()
		return fmt.Sprintf("%d", v)
	case bsontype.Int64:
		v, _ := rv.Int64OK()
		return fmt.Sprintf("%d", v)
	case bsontype.Double:
		v, _ := rv.DoubleOK()
		return fmt.Sprintf("%v", v)
	case bsontype.Boolean:
		v, _ := rv.BooleanOK()
		return fmt.Sprintf("%v", v)
	default:
		return ""
	}
}

func ifaceToString(val interface{}) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func anyToInt(val interface{}) int {
	switch v := val.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return 0
	}
}

func isValidCRMMatch(fullString string, name string) bool {
	if fullString == "" {
		return false
	}
	parts := strings.Split(fullString, "/")
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return false
	}

	for _, part := range parts {
		p := strings.ToLower(strings.TrimSpace(part))
		if strings.Contains(p, name) {
			return strings.Contains(p, "crm")
		}
	}
	return false
}

<<<<<<< HEAD
func getOfficeVisit(name string, start, end time.Time) (int64, error) {

	collection := config.GetCollection("ZoomDB", "salesleads")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// Date filter
	filter := bson.M{
		"Date of Enrollment": bson.M{
			"$gte": start,
			"$lte": end,
		},
		"$and": []bson.M{
			{
				"L2/L3": bson.M{
					"$regex":   name,
					"$options": "i",
				},
			},
			{
				"L2/L3": bson.M{
					"$regex":   "OV",
					"$options": "i",
				},
			},
		},
	}

	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func getTotalOfficeVisit(name string, start, end time.Time) (int64, error) {

	collection := config.GetCollection("ZoomDB", "officevisits")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// Date filter
	filter := bson.M{
		"Date": bson.M{
			"$gte": start,
			"$lte": end,
		},
		"Fixed For": bson.M{
			"$regex":   name,
			"$options": "i",
		},
		// "Fixed For": name,
	}

	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func getCRMWebNewLeadCountByEmployee(collection *mongo.Collection, employeeID string) (int64, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// convert string → int
	empID, err := strconv.Atoi(employeeID)
	if err != nil {
		return 0, fmt.Errorf("invalid employee id: %v", err)
	}

	// filter
	filter := bson.M{
		"employeeid": empID,
		"lead":       "new",
		"lead source": bson.M{
			"$regex":   "web",
			"$options": "i",
		},
	}

	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func getCRMTotalNewLeadCountByEmployee(collection *mongo.Collection, employeeID string) (int64, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// convert string → int
	empID, err := strconv.Atoi(employeeID)
	if err != nil {
		return 0, fmt.Errorf("invalid employee id: %v", err)
	}

	// filter
	filter := bson.M{
		"employeeid": empID,
		"lead":       "new",
		// "lead source": bson.M{
		// 	"$regex":   "web",
		// 	"$options": "i",
		// },
	}

	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func getSalesReportByYear(name string) map[string]map[string]int {

	collection := config.GetCollection("ZoomDB", "salesleads")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pipeline := mongo.Pipeline{
		{{"$match", bson.D{
			{"$or", bson.A{
				bson.D{{"L1", bson.D{{"$regex", name}, {"$options", "i"}}}},
				bson.D{{"L2/L3", bson.D{{"$regex", name}, {"$options", "i"}}}},
			}},
		}}},
		{{"$group", bson.D{
			{"_id", "$Year"},
			{"L1", bson.D{{"$sum", bson.D{
				{"$cond", bson.A{
					bson.D{{"$regexMatch", bson.D{{"input", "$L1"}, {"regex", name}, {"options", "i"}}}},
					1, 0,
				}},
			}}}},
			{"L2L3", bson.D{{"$sum", bson.D{
				{"$cond", bson.A{
					bson.D{{"$regexMatch", bson.D{{"input", "$L2/L3"}, {"regex", name}, {"options", "i"}}}},
					1, 0,
				}},
			}}}},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		fmt.Println("Aggregation error:", err)
		return nil
	}

	var results []YearSales
	if err := cursor.All(ctx, &results); err != nil {
		fmt.Println("Cursor decode error:", err)
		return nil
	}

	final := map[string]map[string]int{}

	for _, r := range results {
		final[r.ID] = map[string]int{
			"L1":   r.L1,
			"L2L3": r.L2L3,
=======
func sortFinalStaffReports(reports []StaffReport) {
	sort.SliceStable(reports, func(i, j int) bool {
		if reports[i].Branch != reports[j].Branch {
			return reports[i].Branch < reports[j].Branch
>>>>>>> 18fe215b016abdeae70cd0fc8a955a21a3b6bb4b
		}
		if reports[i].Name != reports[j].Name {
			return reports[i].Name < reports[j].Name
		}
		return reports[i].EmployeeID < reports[j].EmployeeID
	})
}

func sortFinalDailyReports(reports []StaffDailyReport) {
	sort.SliceStable(reports, func(i, j int) bool {
		if reports[i].Branch != reports[j].Branch {
			return reports[i].Branch < reports[j].Branch
		}
		if reports[i].Name != reports[j].Name {
			return reports[i].Name < reports[j].Name
		}
		return reports[i].EmployeeID < reports[j].EmployeeID
	})
}

func cleanName(value string) string {
	re := regexp.MustCompile(`\s+(L\d(\/\d)?|OV).*`)
	return strings.TrimSpace(re.ReplaceAllString(value, ""))
}

func removeDuplicates(arr []string) []string {
	keys := make(map[string]bool)
	list := []string{}
	for _, entry := range arr {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}

// GetAdvisingNumbersByEmployeeID returns all phone numbers for a given employeeid.
func (c *AdvisingController) GetAdvisingNumbersByEmployeeID(employeeID string) ([]string, error) {
	advisingCollection := config.GetCollection("ZoomDB", "advisingleads")

	timeoutCtx := context.Background()

	cursor, err := advisingCollection.Find(
		timeoutCtx,
		bson.M{"employeeid": employeeID},
		options.Find().SetProjection(bson.M{"_id": 0, "phone1": 1, "phone2": 1, "phone3": 1, "phone4": 1}),
	)
	if err != nil {
		return []string{}, err
	}
	defer cursor.Close(timeoutCtx)

	var results []bson.M
	if err := cursor.All(timeoutCtx, &results); err != nil {
		return []string{}, err
	}

	advisingNumbers := []string{}
	for _, doc := range results {
		for _, field := range []string{"phone1", "phone2", "phone3", "phone4"} {
			if val, ok := doc[field].(string); ok && val != "" {
				advisingNumbers = append(advisingNumbers, val)
			}
		}
	}

	return removeDuplicates(advisingNumbers), nil
}

// GetCRMLeadsNumbersByEmployeeID returns all phone numbers for a given employeeid.
func (c *crmLeadsController) GetCRMLeadsNumbersByEmployeeID(employeeID string) ([]string, error) {
	crmCollection := config.GetCollection("ZoomDB", "crmleads")

	ctx := context.Background()

	var queryKey interface{} = employeeID
	if empIDInt64, err := strconv.ParseInt(employeeID, 10, 64); err == nil {
		queryKey = empIDInt64
	}

	cursor, err := crmCollection.Find(
		ctx,
		bson.M{"employeeid": queryKey},
		options.Find().SetProjection(bson.M{"_id": 0, "mobile": 1, "home phone": 1, "phone number": 1}),
	)
	if err != nil {
		return []string{}, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return []string{}, err
	}

	phoneFields := []string{"mobile", "home phone", "phone number"}
	mobileNumbers := []string{}
	for _, doc := range results {
		for _, field := range phoneFields {
			if val, ok := doc[field]; ok {
				switch v := val.(type) {
				case int:
					mobileNumbers = append(mobileNumbers, fmt.Sprintf("%d", v))
				case int32:
					mobileNumbers = append(mobileNumbers, fmt.Sprintf("%d", v))
				case int64:
					mobileNumbers = append(mobileNumbers, fmt.Sprintf("%d", v))
				case float64:
					mobileNumbers = append(mobileNumbers, fmt.Sprintf("%.0f", v))
				case string:
					if v != "" {
						mobileNumbers = append(mobileNumbers, v)
					}
				}
			}
		}
	}

	return removeDuplicates(mobileNumbers), nil
}

func (c *ClientLeadsController) GetClientLeadsNumbersByEmployeeID(employeeID string) ([]string, error) {
	clientCollection := config.GetCollection("ZoomDB", "clients")

	ctx := context.Background()

	cursor, err := clientCollection.Find(
		ctx,
		bson.M{"employeeId": employeeID},
		options.Find().SetProjection(bson.M{"_id": 0, "follow_up": 1, "parentNumber": 1, "number": 1}),
	)
	if err != nil {
		return []string{}, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return []string{}, err
	}

	allNumbers := []string{}
	for _, doc := range results {
		for _, field := range []string{"follow_up", "parentNumber", "number"} {
			if val, ok := doc[field]; ok {
				switch v := val.(type) {
				case string:
					if v != "" {
						allNumbers = append(allNumbers, v)
					}
				case int, int32, int64:
					allNumbers = append(allNumbers, fmt.Sprintf("%d", v))
				case float64:
					allNumbers = append(allNumbers, fmt.Sprintf("%.0f", v))
				}
			}
		}
	}

	return removeDuplicates(allNumbers), nil
}

func (c *DialerLeadsController) GetDialerLeadsNumbersByEmployeeID(employeeID string) ([]string, error) {
	dialerCollection := config.GetCollection("ZoomDB", "dialerleads")

	ctx := context.Background()

	cursor, err := dialerCollection.Find(
		ctx,
		bson.M{"employeeid": employeeID},
		options.Find().SetProjection(bson.M{"_id": 0, "mobile": 1, "home phone": 1, "phone number": 1}),
	)
	if err != nil {
		return []string{}, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return []string{}, err
	}

	phoneFields := []string{"mobile", "home phone", "phone number"}
	mobileNumbers := []string{}
	for _, doc := range results {
		for _, field := range phoneFields {
			if val, ok := doc[field]; ok {
				strVal := fmt.Sprintf("%v", val)
				if strVal != "" && strVal != "<nil>" {
					mobileNumbers = append(mobileNumbers, strVal)
				}
			}
		}
	}

	return removeDuplicates(mobileNumbers), nil
}
