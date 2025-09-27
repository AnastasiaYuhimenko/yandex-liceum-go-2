package main

import (
	"strings"
	"time"
)

type Ticket struct {
	Ticket string
	User   string
	Status string
	Date   time.Time
}

func GetTasks(text string, user *string, status *string) []Ticket {
	chatHistory := strings.Split(text, "\n")
	var formatedHistory []Ticket
	var res []Ticket
	for _, line := range chatHistory {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		splitedLine := strings.Split(line, "_")
		if strings.HasPrefix(splitedLine[0], "TICKET-") != true {
			continue
		}
		if len(splitedLine) != 4 {
			continue
		}
		ticket := splitedLine[0]
		user_n := splitedLine[1]
		status_n := splitedLine[2]
		date, err := time.Parse("2006-01-02", splitedLine[3])
		if err != nil {
			continue
		}
		formatedHistory = append(formatedHistory, Ticket{Ticket: ticket, User: user_n, Status: status_n, Date: date})
	}

	for _, el := range formatedHistory {
		userMatch := user == nil || el.User == *user
		statusMatch := status == nil || el.Status == *status
		if userMatch && statusMatch {
			res = append(res, el)
		}
	}

	return res
}
