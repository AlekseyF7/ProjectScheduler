package models

type TestStr struct {
	PromptString string `json:"promptString"`
}

type Schedule struct {
	Days []Day `json:"days"`
}

type Day struct {
	DayTitle   string `json:"dayTitle"`
	DayClasses []DayClass
}

type DayClass struct {
	ClassNumber int64  `json:"classNumber"`
	ClassLetter string `json:"classLetter"`
	Subjects    []Subject
}

type Subject struct {
	SubjectNumber int64  `json:"subjectNumber"`
	SubjectName   string `json:"subjectName"`
}
