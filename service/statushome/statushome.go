package statushome

import (
	"DevOpsMiniProject/repository"
	"DevOpsMiniProject/util"
	"context"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"os"
	"time"
)

type StatusHome interface {
	GetAllInfo(c fiber.Ctx) error
}

type statusHome struct {
	userRepository repository.UserRepository
}

func (s statusHome) GetAllInfo(c fiber.Ctx) error {
	util.IncrementRequest()
	environment := os.Getenv("APP_ENV")
	status := "Running"
	version := util.Version
	hostname, _ := os.Hostname()
	uptime := util.Uptime()
	totalRequests := int64(util.GetTotalRequests())
	ctx, cancel := context.WithTimeout(c.Context(), 1*time.Second)
	defer cancel()
	dbStatus := "🟢connected"
	if err := s.userRepository.PingDB(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			dbStatus = "🟡timeout"
		} else {
			dbStatus = "🔴disconnected"
		}
	}
	redisStatus := "🟡Not Configured"
	buildTime := util.Buildtime()
	startTime := util.StartTime()
	processID := os.Getpid()

	output := fmt.Sprintf(`
	Mini Production Platform
	=========================

	Runtime Overview
	-------------------------
	Status: %s
	Environment: %s
	Version: %s
	Build Time: %s 

	Pod Information
	-------------------------
	Hostname (Pod): %s
	Process ID: %d
	Start Time: %s
	Uptime: %s
	Total Requests: %d

	Dependencies
	-------------------------
	Database Status: %s
	Redis Status: %s
	`, status, environment, version, buildTime, hostname, processID, startTime, uptime, totalRequests, dbStatus, redisStatus)

	return c.SendString(output)
}

func ProvideHomeService(repo repository.UserRepository) StatusHome {
	return &statusHome{userRepository: repo}
}
