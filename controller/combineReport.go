package controller

import (
	"context"
	"fmt"
	"go_fiber_Zoom_Report/config"
	"go_fiber_Zoom_Report/models"
	"go_fiber_Zoom_Report/utils"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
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
	Name       string `json:"name"`
	Branch     string `json:"branch"`
	EmployeeID string `json:"employeeId"`
	Profile    string `json:"profile"`
	Device     bool   `bson:"device" json:"device"`
	// CallCount         int64                     `json:"callCount"`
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

func GetCombineReport(c *fiber.Ctx) error {
	fromDateStr := c.Query("fromDate")
	toDateStr := c.Query("toDate")

	startOfDay, endOfDay, err := utils.ParseDateRange(fromDateStr, toDateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid date format. Use YYYY-MM-DD"})
	}

	fmt.Println("🕐 Start:", startOfDay)
	fmt.Println("🕐 End:", endOfDay)

	cacheKey := fmt.Sprintf("lms:report:overall:%s:%s", fromDateStr, toDateStr)
	if empID := c.Query("employeeId"); empID != "" {
		cacheKey = fmt.Sprintf("lms:report:overall:%s:%s:%s", fromDateStr, toDateStr, empID)
	}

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

	if err != nil {
		fmt.Println("❌ Error fetching staff:", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch staff: " + err.Error()})
	}

	var staffList []models.Staff
	if err := cursor.All(ctx, &staffList); err != nil {
		fmt.Println("❌ Error decoding staff:", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to decode staff: " + err.Error()})
	}

	fmt.Printf("👥 Matched %d staff members for report\n", len(staffList))

	// Deterministic ordering across pages
	sort.SliceStable(staffList, func(i, j int) bool {
		if staffList[i].Branch == staffList[j].Branch {
			return staffList[i].Name < staffList[j].Name
		}
		return staffList[i].Branch < staffList[j].Branch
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
		c.Set("X-Total-Staff", strconv.Itoa(totalStaff))
		c.Set("X-Current-Page", strconv.Itoa(page))
		c.Set("X-Total-Pages", strconv.Itoa((totalStaff+limit-1)/limit))
		c.Set("X-Chunk-Size", strconv.Itoa(limit))
		fmt.Printf("📦 Serving chunk page=%d, limit=%d: %d staff (total: %d)\n", page, limit, len(staffList), totalStaff)
	}

	if len(staffList) == 0 {
		return c.JSON([]StaffReport{})
	}

	finalReport := make([]StaffReport, len(staffList))

	// --- Bounded Worker Pool (8 Concurrent Workers) ---
	numWorkers := 8
	if len(staffList) < numWorkers {
		numWorkers = len(staffList)
	}

	jobs := make(chan int, len(staffList))
	var workerWg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		workerWg.Add(1)
		go func() {
			defer workerWg.Done()
			for i := range jobs {
				s := staffList[i]
				empID := s.EmployeeID
				name := s.Name
				branch := s.Branch
				profile := s.Profile
				device := s.Device

				var (
					advisingNumbers []string
					crmNumbers      []string
					zoomNumbers     []string
					dialerNumbers   []string
				)

				wg := sync.WaitGroup{}
				wg.Add(4)

				go func() {
					defer wg.Done()
					advisingNumbers, _ = (&AdvisingController{}).GetAdvisingNumbersByEmployeeID(empID)
				}()
				go func() {
					defer wg.Done()
					crmNumbers, _ = (&crmLeadsController{}).GetCRMLeadsNumbersByEmployeeID(empID)
				}()
				go func() {
					defer wg.Done()
					zoomNumbers, _ = (&ClientLeadsController{}).GetClientLeadsNumbersByEmployeeID(empID)
				}()
				go func() {
					defer wg.Done()
					dialerNumbers, _ = (&DialerLeadsController{}).GetDialerLeadsNumbersByEmployeeID(empID)
				}()
				wg.Wait()

				// Combine both slices
				allNumbers := append(zoomNumbers, dialerNumbers...)
				allNumbers = removeDuplicates(allNumbers)

				officePhone := append(allNumbers, advisingNumbers...)
				officePhone = append(officePhone, crmNumbers...)
				officePhone = removeDuplicates(officePhone)

				// Calculate each report section
				dilerReport := getCallReport(callLogsCollection, empID, allNumbers, startOfDay, endOfDay)
				crmReport := getCallReport(callLogsCollection, empID, crmNumbers, startOfDay, endOfDay)
				advisorReport := getCallReport(callLogsCollection, empID, advisingNumbers, startOfDay, endOfDay)
				officeCallReport := getOfficePhoneCallReport(callLogsCollection, empID, device, officePhone, startOfDay, endOfDay)
				avyuktaReport := getAvyuktaCallReport(avyuktaCallCallection, empID, startOfDay, endOfDay)
				attendee, totalAttendees := getAttendeeCounts(name, startOfDay, endOfDay)
				crmLeadCount, _ := getCRMWebNewLeadCountByEmployee(crmleadsCollection, empID)
				totalCrmLeadCount, _ := getCRMTotalNewLeadCountByEmployee(crmleadsCollection, empID)
				sales := getSalesReport(name, startOfDay, endOfDay)
				crmSales := getCRMSalesReport(name, startOfDay, endOfDay)
				ov, _ := getOfficeVisit(name, startOfDay, endOfDay)
				tov, _ := getTotalOfficeVisit(name, startOfDay, endOfDay)
				yearSale := getSalesReportByYear(name)

				finalReport[i] = StaffReport{
					Name:              name,
					Branch:            branch,
					EmployeeID:        empID,
					Profile:           profile,
					Device:            device,
					Attendee:          attendee,
					TotalAttendee:     totalAttendees,
					Sales:             sales,
					YearSale:          yearSale,
					Ov:                ov,
					Tov:               tov,
					CRMSales:          crmSales,
					CRMLeadsCount:     crmLeadCount,
					TotalCrmLeadCount: totalCrmLeadCount,
					DilerReport:       dilerReport,
					CRMReport:         crmReport,
					AdvisorReport:     advisorReport,
					AvyuktaReport:     avyuktaReport,
					OfficePhoneReport: officeCallReport,
				}
			}
		}()
	}

	for i := 0; i < len(staffList); i++ {
		jobs <- i
	}
	close(jobs)
	workerWg.Wait()

	// Step 1: Sort finalReport dynamically by branch (ascending)
	sort.Slice(finalReport, func(i, j int) bool {
		return finalReport[i].Branch < finalReport[j].Branch
	})

	// Optional: within same branch, sort by Name
	sort.SliceStable(finalReport, func(i, j int) bool {
		if finalReport[i].Branch == finalReport[j].Branch {
			return finalReport[i].Name < finalReport[j].Name
		}
		return false
	})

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

	cacheKey := fmt.Sprintf("lms:report:daily:%s:%s", fromDateStr, toDateStr)
	if empID := c.Query("employeeId"); empID != "" {
		cacheKey = fmt.Sprintf("lms:report:daily:%s:%s:%s", fromDateStr, toDateStr, empID)
	}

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
	avyuktaCallLogs := config.GetCollection("ZoomDB", "avyuktacalls")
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

	if err != nil {
		fmt.Println("❌ Error fetching staff:", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch staff: " + err.Error()})
	}

	var staffList []models.Staff
	if err := cursor.All(ctx, &staffList); err != nil {
		fmt.Println("❌ Error decoding staff:", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to decode staff: " + err.Error()})
	}

	fmt.Printf("👥 Matched %d staff members for daily report\n", len(staffList))

	// Deterministic ordering across pages
	sort.SliceStable(staffList, func(i, j int) bool {
		if staffList[i].Branch == staffList[j].Branch {
			return staffList[i].Name < staffList[j].Name
		}
		return staffList[i].Branch < staffList[j].Branch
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
		c.Set("X-Total-Staff", strconv.Itoa(totalStaff))
		c.Set("X-Current-Page", strconv.Itoa(page))
		c.Set("X-Total-Pages", strconv.Itoa((totalStaff+limit-1)/limit))
		c.Set("X-Chunk-Size", strconv.Itoa(limit))
		fmt.Printf("📦 Serving daily chunk page=%d, limit=%d: %d staff (total: %d)\n", page, limit, len(staffList), totalStaff)
	}

	if len(staffList) == 0 {
		return c.JSON([]StaffDailyReport{})
	}

	finalReport := make([]StaffDailyReport, len(staffList))

	// --- Bounded Worker Pool (8 Concurrent Workers) ---
	numWorkers := 8
	if len(staffList) < numWorkers {
		numWorkers = len(staffList)
	}

	jobs := make(chan int, len(staffList))
	var workerWg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		workerWg.Add(1)
		go func() {
			defer workerWg.Done()
			for i := range jobs {
				s := staffList[i]
				empID := s.EmployeeID
				name := s.Name
				branch := s.Branch
				profile := s.Profile
				device := s.Device

				var (
					advisingNumbers []string
					crmNumbers      []string
					zoomNumbers     []string
					dialerNumbers   []string
				)

				wg := sync.WaitGroup{}
				wg.Add(4)

				go func() {
					defer wg.Done()
					advisingNumbers, _ = (&AdvisingController{}).GetAdvisingNumbersByEmployeeID(empID)
				}()
				go func() {
					defer wg.Done()
					crmNumbers, _ = (&crmLeadsController{}).GetCRMLeadsNumbersByEmployeeID(empID)
				}()
				go func() {
					defer wg.Done()
					zoomNumbers, _ = (&ClientLeadsController{}).GetClientLeadsNumbersByEmployeeID(empID)
				}()
				go func() {
					defer wg.Done()
					dialerNumbers, _ = (&DialerLeadsController{}).GetDialerLeadsNumbersByEmployeeID(empID)
				}()
				wg.Wait()

				// Combine both slices
				allNumbers := append(zoomNumbers, dialerNumbers...)
				allNumbers = removeDuplicates(allNumbers)

				officePhone := append(allNumbers, advisingNumbers...)
				officePhone = append(officePhone, crmNumbers...)
				officePhone = removeDuplicates(officePhone)

				// Calculate each report section
				dilerReport, _ := getDailyCallReport(callLogsCollection, empID, allNumbers, startOfDay, endOfDay)
				crmReport, _ := getDailyCallReport(callLogsCollection, empID, crmNumbers, startOfDay, endOfDay)
				advisorReport, _ := getDailyCallReport(callLogsCollection, empID, advisingNumbers, startOfDay, endOfDay)
				officeCallReport := getOfficePhoneCallTimeByDate(callLogsCollection, empID, device, officePhone, startOfDay, endOfDay)
				avyuktaReport, _ := getDailyAvyuktaCallSummary(avyuktaCallLogs, name, startOfDay, endOfDay)
				attendee, totalAttendees := getAttendeeCounts(name, startOfDay, endOfDay)
				crmLeadCount, _ := getCRMWebNewLeadCountByEmployee(crmleadsCollection, empID)
				totalCrmLeadCount, _ := getCRMTotalNewLeadCountByEmployee(crmleadsCollection, empID)
				intrested, totalIntrested := getIntrestedCounts(name, startOfDay, endOfDay)
				registration, totalRegistration := getRegistrationCounts(name, startOfDay, endOfDay)
				sales := getSalesReport(name, startOfDay, endOfDay)
				crmSales := getCRMSalesReport(name, startOfDay, endOfDay)
				ov, _ := getOfficeVisit(name, startOfDay, endOfDay)
				tov, _ := getTotalOfficeVisit(name, startOfDay, endOfDay)
				yearSale := getSalesReportByYear(name)
				callCount, _ := getCallLogsCount(empID, name, officePhone, device, startOfDay, endOfDay)

				finalReport[i] = StaffDailyReport{
					Name:              name,
					Branch:            branch,
					EmployeeID:        empID,
					Profile:           profile,
					Device:            device,
					CallCount:         callCount,
					Attendee:          attendee,
					TotalAttendee:     totalAttendees,
					Registration:      registration,
					TotalRegistration: totalRegistration,
					Intrested:         intrested,
					TotalIntrested:    totalIntrested,
					Sales:             sales,
					YearSale:          yearSale,
					Ov:                ov,
					Tov:               tov,
					CRMSales:          crmSales,
					CRMLeadsCount:     crmLeadCount,
					TotalCrmLeadCount: totalCrmLeadCount,
					DilerReport:       dilerReport,
					CRMReport:         crmReport,
					AdvisorReport:     advisorReport,
					AvyuktaReport:     avyuktaReport,
					OfficePhoneReport: officeCallReport,
				}
			}
		}()
	}

	for i := 0; i < len(staffList); i++ {
		jobs <- i
	}
	close(jobs)
	workerWg.Wait()

	// Step 1: Sort finalReport dynamically by branch (ascending)
	sort.Slice(finalReport, func(i, j int) bool {
		return finalReport[i].Branch < finalReport[j].Branch
	})

	// Optional: within same branch, sort by Name
	sort.SliceStable(finalReport, func(i, j int) bool {
		if finalReport[i].Branch == finalReport[j].Branch {
			return finalReport[i].Name < finalReport[j].Name
		}
		return false
	})

	return c.JSON(finalReport)
}

func getAvyuktaCallReport(callLogsCollection *mongo.Collection, employeeID string, start, end time.Time) ReportBlock {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	filter := bson.M{
		"employeeid": employeeID,
		"call_date": bson.M{
			"$gte": start,
			"$lte": end,
		},
	}

	// Create aggregation pipeline
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$sort", Value: bson.M{"call_date": 1}}},
	}

	cursor, err := callLogsCollection.Aggregate(ctx, pipeline)
	if err != nil {
		fmt.Println("Error fetching logs:", err)
		return ReportBlock{}
	}

	defer cursor.Close(ctx)

	var logs []bson.M
	cursor.All(ctx, &logs)

	if len(logs) == 0 {
		return ReportBlock{}
	}

	totalCount := len(logs)
	totalDuration := 0
	nonZero := 0
	zero := 0

	// Loop through logs to calculate durations
	for _, log := range logs {
		durationAny, ok := log["lenth_in_sec"]
		if !ok {
			continue
		}

		var duration int
		switch v := durationAny.(type) {
		case int32:
			duration = int(v)
		case int64:
			duration = int(v)
		case float64:
			duration = int(v)
		}

		totalDuration += duration
		if duration > 0 {
			nonZero++
		} else {
			zero++
		}
	}
	// First and last call (sorted already)
	firstCall := logs[0]
	lastCall := logs[len(logs)-1]

	return ReportBlock{
		TotalCount:           totalCount,
		NonZeroDurationCount: nonZero,
		ZeroDurationCount:    zero,
		TotalDuration:        totalDuration,
		FirstCallObject:      firstCall,
		LastCallObject:       lastCall,
	}
}

func getCallReport(callLogsCollection *mongo.Collection, employeeID string, numbers []string, start, end time.Time) ReportBlock {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	filter := bson.M{
		"employeeId": employeeID,
		"timestamp": bson.M{
			"$gte": start,
			"$lte": end,
		},
		"phoneNumber": bson.M{"$in": numbers},
	}

	pipeline := mongo.Pipeline{
		{{"$match", filter}},
		{{"$sort", bson.M{"timestamp": 1}}},
	}

	cursor, err := callLogsCollection.Aggregate(ctx, pipeline)
	if err != nil {
		fmt.Println("Error fetching logs:", err)
		return ReportBlock{}
	}
	var logs []bson.M
	cursor.All(ctx, &logs)

	if len(logs) == 0 {
		return ReportBlock{}
	}

	totalCount := len(logs)
	totalDuration := 0
	nonZero := 0
	zero := 0

	for _, log := range logs {
		durStr, _ := log["duration"].(string)
		dur, _ := strconv.Atoi(durStr)
		totalDuration += dur
		if dur > 0 {
			nonZero++
		} else {
			zero++
		}
	}

	firstCall := logs[0]
	lastCall := logs[len(logs)-1]

	return ReportBlock{
		TotalCount:           totalCount,
		NonZeroDurationCount: nonZero,
		ZeroDurationCount:    zero,
		TotalDuration:        totalDuration,
		FirstCallObject:      firstCall,
		LastCallObject:       lastCall,
	}
}

func getOfficePhoneCallReport(callLogsCollection *mongo.Collection, employeeID string, device bool, numbers []string, start, end time.Time) ReportBlock {

	// If device is false → return empty report
	if !device {
		return ReportBlock{
			TotalCount:           0,
			NonZeroDurationCount: 0,
			ZeroDurationCount:    0,
			TotalDuration:        0,
			FirstCallObject:      nil,
			LastCallObject:       nil,
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	filter := bson.M{
		"employeeId": employeeID,
		"timestamp": bson.M{
			"$gte": start,
			"$lte": end,
		},
		"phoneNumber": bson.M{"$nin": numbers},
	}

	pipeline := mongo.Pipeline{
		{{"$match", filter}},
		{{"$sort", bson.M{"timestamp": 1}}},
	}

	cursor, err := callLogsCollection.Aggregate(ctx, pipeline)
	if err != nil {
		fmt.Println("Error fetching logs:", err)
		return ReportBlock{}
	}
	var logs []bson.M
	cursor.All(ctx, &logs)

	if len(logs) == 0 {
		return ReportBlock{}
	}

	totalCount := len(logs)
	totalDuration := 0
	nonZero := 0
	zero := 0

	for _, log := range logs {
		durStr, _ := log["duration"].(string)
		dur, _ := strconv.Atoi(durStr)
		totalDuration += dur
		if dur > 0 {
			nonZero++
		} else {
			zero++
		}
	}

	firstCall := logs[0]
	lastCall := logs[len(logs)-1]

	return ReportBlock{
		TotalCount:           totalCount,
		NonZeroDurationCount: nonZero,
		ZeroDurationCount:    zero,
		TotalDuration:        totalDuration,
		FirstCallObject:      firstCall,
		LastCallObject:       lastCall,
	}
}

func getOfficePhoneCallTimeByDate(
	callLogsCollection *mongo.Collection,
	employeeID string,
	device bool,
	numbers []string,
	start, end time.Time,
) []EveryDayReport {

	if !device {
		return []EveryDayReport{}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	filter := bson.M{
		"employeeId": employeeID,
		"timestamp": bson.M{
			"$gte": start,
			"$lte": end,
		},
		"phoneNumber": bson.M{
			"$nin": numbers,
		},
	}

	// pipeline := mongo.Pipeline{
	// 	{{"$match", filter}},
	// 	{{
	// 		"$group", bson.M{
	// 			"_id": bson.M{
	// 				"$dateToString": bson.M{
	// 					"format": "%d-%m-%Y",
	// 					"date":   "$timestamp",
	// 				},
	// 			},
	// 			"totalTime": bson.M{
	// 				"$sum": bson.M{
	// 					"$toInt": "$duration",
	// 				},
	// 			},
	// 			"totalCount": bson.M{
	// 				"$sum": 1,
	// 			},
	// 		},
	// 	}},
	// 	// {{"$sort", bson.M{"_id": 1}}},
	// }

	pipeline := mongo.Pipeline{
		{{"$match", filter}},
		{{
			"$addFields", bson.M{
				"dateStr": bson.M{
					"$dateToString": bson.M{
						"format": "%d-%m-%Y",
						"date":   "$timestamp",
					},
				},
			},
		}},
		{{
			"$group", bson.M{
				"_id": "$dateStr",
				"totalTime": bson.M{
					"$sum": bson.M{
						"$toInt": "$duration",
					},
				},
				"totalCount": bson.M{
					"$sum": 1,
				},
				"connectCount": bson.M{
					"$sum": bson.M{
						"$cond": []interface{}{
							bson.M{
								"$gt": []interface{}{
									bson.M{"$toInt": "$duration"},
									0,
								},
							},
							1,
							0,
						},
					},
				},
			},
		}},
		{{"$sort", bson.M{"_id": 1}}},
	}
	cursor, err := callLogsCollection.Aggregate(ctx, pipeline)
	if err != nil {
		fmt.Println("Error fetching report:", err)
		return []EveryDayReport{}
	}
	defer cursor.Close(ctx)

	// var reports []EveryDayReport

	// if err := cursor.All(ctx, &reports); err != nil {
	// 	fmt.Println("Error decoding report:", err)
	// 	return []EveryDayReport{}
	// }

	// return reports

	var aggResults []EveryDayReport

	if err := cursor.All(ctx, &aggResults); err != nil {
		fmt.Println("Error decoding report:", err)
		return []EveryDayReport{}
	}

	type DailyData struct {
		TotalTime    int
		TotalCount   int
		ConnectCount int
	}

	resultMap := make(map[string]DailyData)

	for _, r := range aggResults {
		resultMap[r.Date] = DailyData{
			TotalTime:    r.TotalTime,
			TotalCount:   r.TotalCount,
			ConnectCount: r.ConnectCount,
		}
	}

	var finalResults []EveryDayReport

	for d := start; !d.After(end); d = d.Add(24 * time.Hour) {

		dateStr := d.Format("02-01-2006")

		data := resultMap[dateStr]

		finalResults = append(finalResults, EveryDayReport{
			Date:         dateStr,
			TotalTime:    data.TotalTime,
			TotalCount:   data.TotalCount,
			ConnectCount: data.ConnectCount,
		})
	}

	return finalResults
}

func getDailyCallReport(callLogsCollection *mongo.Collection, employeeID string, numbers []string, start, end time.Time) ([]EveryDayReport, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Match filter
	matchStage := bson.D{{Key: "$match", Value: bson.M{
		"employeeId":  employeeID,
		"timestamp":   bson.M{"$gte": start, "$lte": end},
		"phoneNumber": bson.M{"$in": numbers},
	}}}

	// Convert timestamp to date string (DD-MM format)
	addFieldsStage := bson.D{{Key: "$addFields", Value: bson.M{
		"dateStr": bson.M{
			"$dateToString": bson.M{
				"format": "%d-%m-%Y",
				"date":   "$timestamp",
			},
		},
	}}}

	// Group by that formatted date
	groupStage := bson.D{{
		Key: "$group",
		Value: bson.M{
			"_id": "$dateStr",
			"totalTime": bson.M{
				"$sum": bson.M{
					"$toInt": "$duration",
				},
			},
			"totalCount": bson.M{
				"$sum": 1,
			},
			"connectCount": bson.M{
				"$sum": bson.M{
					"$cond": []interface{}{
						bson.M{
							"$gt": []interface{}{
								bson.M{"$toInt": "$duration"},
								0,
							},
						},
						1,
						0,
					},
				},
			},
		},
	}}

	// Sort by date
	sortStage := bson.D{{Key: "$sort", Value: bson.M{"_id": 1}}}

	pipeline := mongo.Pipeline{matchStage, addFieldsStage, groupStage, sortStage}

	cursor, err := callLogsCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var aggResults []EveryDayReport
	if err := cursor.All(ctx, &aggResults); err != nil {
		return nil, err
	}

	// Convert aggregation results into a map (for quick lookup)
	// resultMap := make(map[string]int)

	type DailyData struct {
		TotalTime    int
		TotalCount   int
		ConnectCount int
	}

	resultMap := make(map[string]DailyData)
	for _, r := range aggResults {
		// resultMap[r.Date] = r.TotalTime
		resultMap[r.Date] = DailyData{
			TotalTime:    r.TotalTime,
			TotalCount:   r.TotalCount,
			ConnectCount: r.ConnectCount,
		}
	}

	// Fill missing days with totalTime = 0
	var finalResults []EveryDayReport
	for d := start; !d.After(end); d = d.Add(24 * time.Hour) {
		dateStr := d.Format("02-01-2006") // same format as $dateToString
		// totalTime := resultMap[dateStr]
		data := resultMap[dateStr]
		finalResults = append(finalResults, EveryDayReport{
			Date: dateStr,
			// TotalTime: totalTime,
			TotalTime:    data.TotalTime,
			TotalCount:   data.TotalCount,
			ConnectCount: data.ConnectCount,
		})
	}

	return finalResults, nil
}

func getDailyAvyuktaCallSummary(collection *mongo.Collection, fullName string, start, end time.Time) ([]EveryDayReport, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stage 1: Filter between startDate and endDate
	matchStage := bson.D{{Key: "$match", Value: bson.M{
		"full_name": fullName,
		"call_date": bson.M{"$gte": start, "$lte": end},
	}}}

	// Step 2: Convert call_date to a formatted string (like "30-10")
	addFieldsStage := bson.D{{Key: "$addFields", Value: bson.M{
		"dateStr": bson.M{
			"$dateToString": bson.M{
				"format": "%d-%m-%Y",
				"date":   "$call_date",
			},
		},
	}}}

	// Step 3: Group by date (DD-MM) and sum total time
	groupStage := bson.D{{Key: "$group", Value: bson.M{
		"_id":       "$dateStr",
		"totalTime": bson.M{"$sum": "$lenth_in_sec"},
		"totalCount": bson.M{
			"$sum": 1,
		},
		"connectCount": bson.M{
			"$sum": bson.M{
				"$cond": []interface{}{
					bson.M{
						"$gt": []interface{}{"$lenth_in_sec", 0},
					},
					1,
					0,
				},
			},
		},
	}}}

	// Step 4: Sort by date ascending
	sortStage := bson.D{{Key: "$sort", Value: bson.M{"_id": 1}}}

	pipeline := mongo.Pipeline{matchStage, addFieldsStage, groupStage, sortStage}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var aggResults []EveryDayReport
	if err := cursor.All(ctx, &aggResults); err != nil {
		return nil, err
	}

	// Convert aggregation results into a map for quick lookup
	// resultMap := make(map[string]int)
	// for _, r := range aggResults {
	// 	resultMap[r.Date] = r.TotalTime
	// }

	type DailyData struct {
		TotalTime    int
		TotalCount   int
		ConnectCount int
	}

	resultMap := make(map[string]DailyData)

	for _, r := range aggResults {
		resultMap[r.Date] = DailyData{
			TotalTime:    r.TotalTime,
			TotalCount:   r.TotalCount,
			ConnectCount: r.ConnectCount,
		}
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
		}
	}

	// --- Pipeline 2: Sum all attendees for that team (no date filter) ---
	pipelineTotal := mongo.Pipeline{
		{{"$match", bson.D{
			{"Team", team},
		}}},
		{{"$group", bson.D{
			{"_id", nil},
			{"total", bson.D{{"$sum", "$Attendees"}}},
		}}},
	}

	var totalResult []bson.M
	totalCur, _ := collection.Aggregate(ctx, pipelineTotal)
	totalCur.All(ctx, &totalResult)

	var totalAttendees int
	// if len(totalResult) > 0 {
	// 	totalAttendees = totalResult[0]["total"].(int)
	// }

	if len(totalResult) > 0 {
		switch v := totalResult[0]["total"].(type) {
		case int32:
			totalAttendees = int(v)
		case int64:
			totalAttendees = int(v)
		case float64:
			totalAttendees = int(v)
		}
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
			}
		}

		return false
	}

	// 🔥 STEP 2: Accurate counting
	for _, r := range results {

		// ✅ L1 check (correct logic)
		if isValidCRMMatch(r.L1, name) {
			count["L1"]++
		}

		// ✅ L2/L3 check (correct logic)
		if isValidCRMMatch(r.L2L3, name) {
			count["L2L3"]++
		}
	}

	return count
}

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
		}
	}

	return final
}

func cleanName(value string) string {
	re := regexp.MustCompile(`\s+(L\d(\/\d)?|OV).*`)
	return strings.TrimSpace(re.ReplaceAllString(value, ""))
}

// GetAdvisingNumbersByEmployeeID returns all phone numbers for a given employeeid
func (c *AdvisingController) GetAdvisingNumbersByEmployeeID(employeeID string) ([]string, error) {
	advisingCollection := config.GetCollection("ZoomDB", "advisingleads")

	timeoutCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// fmt.Println(employeeID)

	// Find all documents with this employeeid
	cursor, err := advisingCollection.Find(timeoutCtx, bson.M{"employeeid": employeeID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(timeoutCtx)

	var results []bson.M
	if err := cursor.All(timeoutCtx, &results); err != nil {
		return nil, err
	}

	// Loop through and collect phone numbers
	var advisingNumbers []string
	for _, doc := range results {
		for _, field := range []string{"phone1", "phone2", "phone3", "phone4"} {
			if val, ok := doc[field].(string); ok && val != "" {
				advisingNumbers = append(advisingNumbers, val)
			}
		}
	}

	// Remove duplicates
	uniqueNumbers := removeDuplicates(advisingNumbers)

	return uniqueNumbers, nil
}

// GetCRMLeadsByEmployeeID returns all phone numbers for a given employeeid
func (c *crmLeadsController) GetCRMLeadsNumbersByEmployeeID(employeeID string) ([]string, error) {
	crmCollection := config.GetCollection("ZoomDB", "crmleads")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// fmt.Println(employeeID)

	empIDInt64, err := strconv.ParseInt(employeeID, 10, 64)
	if err != nil {
		return nil, err
	}

	// Find all documents for this employee
	cursor, err := crmCollection.Find(ctx, bson.M{"employeeid": empIDInt64})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	// fmt.Println(cursor)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	// 👇 All possible phone fields
	phoneFields := []string{"mobile", "home phone", "phone number"}

	// Loop through results and get mobile numbers
	var mobileNumbers []string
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

	// Optional: remove duplicates
	mobileNumbers = removeDuplicates(mobileNumbers)

	return mobileNumbers, nil
}

func (c *ClientLeadsController) GetClientLeadsNumbersByEmployeeID(employeeID string) ([]string, error) {
	clientCollection := config.GetCollection("ZoomDB", "clients")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Find all documents for this employeeId
	// cursor, err := clientCollection.Find(ctx, bson.M{"employeeId": employeeID})
	cursor, err := clientCollection.Find(ctx,
		bson.M{"employeeId": employeeID},
		options.Find().SetProjection(bson.M{"follow_up": 1, "parentNumber": 1, "number": 1}),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	var allNumbers []string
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

	allNumbers = removeDuplicates(allNumbers)
	return allNumbers, nil
}

func (c *DialerLeadsController) GetDialerLeadsNumbersByEmployeeID(employeeID string) ([]string, error) {
	dialerCollection := config.GetCollection("ZoomDB", "dialerleads")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Find all documents for this employee
	cursor, err := dialerCollection.Find(ctx, bson.M{
		"employeeid": employeeID,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	// 👇 all fields jo check karne hain
	phoneFields := []string{"mobile", "home phone", "phone number"}

	// Extract all numbers
	var mobileNumbers []string
	for _, doc := range results {
		for _, field := range phoneFields {
			if val, ok := doc[field]; ok {
				strVal := fmt.Sprintf("%v", val)

				// optional: empty check
				if strVal != "" && strVal != "<nil>" {
					mobileNumbers = append(mobileNumbers, strVal)
				}
			}
		}
		// if val, ok := doc["mobile"]; ok {
		// 	mobileNumbers = append(mobileNumbers, fmt.Sprintf("%v", val))
		// }
	}

	// Optional: remove duplicates
	mobileNumbers = removeDuplicates(mobileNumbers)

	return mobileNumbers, nil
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
