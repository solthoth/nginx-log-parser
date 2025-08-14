package models

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type LogResultsTestSuite struct {
	suite.Suite
}

func (suite *LogResultsTestSuite) TestLogEntry_ToGigabytes() {
	got := &LogResults{
		BytesSent: 1024 * 1024 * 1024, // 1GB
	}
	suite.Equal(1.0, got.BytesSentInGigabytes())
}

func TestLogResultsTestSuite(t *testing.T) {
	suite.Run(t, new(LogResultsTestSuite))
}