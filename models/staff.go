package models

type Staff struct {
	EmployeeID string `bson:"employeeId" json:"employeeId"`
	Name       string `bson:"name" json:"name"`
	Branch     string `bson:"branch" json:"branch"`
	Profile    string `bson:"profile" json:"profile"`
	Device     bool   `bson:"device" json:"device"`
}
