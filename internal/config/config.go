package config

import (
	"os"
	"strconv"
	"time"
)

// AppConfig holds all configurable parameters for the auction simulator.
// Values are loaded from environment variables with sensible defaults.
type AppConfig struct {
	ConcurrentAuctions int           // Number of auctions to run concurrently (default: 40)
	BiddersPerAuction  int           // Number of bidders per auction (default: 100)
	AuctionTimeout     time.Duration // Max duration for each auction (default: 2s)
	OutputDir          string        // Directory to write result files (default: "./output")
}

// Load reads configuration from environment variables.
// If a variable is not set, the default value is used.
func Load() AppConfig {
	return AppConfig{
		ConcurrentAuctions: getEnvInt("CONCURRENT_AUCTIONS", 40),
		BiddersPerAuction:  getEnvInt("BIDDERS_PER_AUCTION", 100),
		AuctionTimeout:     getEnvDuration("AUCTION_TIMEOUT", 2*time.Second),
		OutputDir:          getEnvString("OUTPUT_DIR", "./output"),
	}
}

func getEnvInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return parsed
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	parsed, err := time.ParseDuration(val)
	if err != nil {
		return defaultVal
	}
	return parsed
}

func getEnvString(key string, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}
