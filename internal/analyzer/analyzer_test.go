package analyzer

import (
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/solthoth/nginx-log-parser/internal/models"
)

type AnalyzerTestSuite struct {
	suite.Suite
	analyzer *Analyzer
}

func (suite *AnalyzerTestSuite) SetupTest() {
	suiteData := []models.LogEntry{
		{
			BytesSent: 1024,
			ResponseCode: 200,
			RequestURI:   "GET /downloads/product_1 HTTP/1.1",
		},
		{
			BytesSent: 1024,
			ResponseCode: 500,
			RequestURI:   "GET /downloads/product_1 HTTP/1.1",
		},
		{
			BytesSent: 1024,
			ResponseCode: 500,
			RequestURI:   "GET /downloads/product_2 HTTP/1.1",
		},
		{
			BytesSent: 1024,
			ResponseCode: 404,
			RequestURI:   "GET /downloads/product_2 HTTP/1.1",
		},
	}
	suite.analyzer = NewAnalyzer(suiteData)
}

func (suite *AnalyzerTestSuite) TestGetResults() {
	expected := &models.LogResults{
		Success:      1,
		ClientErrors: 1,
		ServerErrors: 2,
		BytesSent:   1024 * 4, // 4KB
		Requests:    map[string]int{
			"GET /downloads/product_1 HTTP/1.1": 2,
			"GET /downloads/product_2 HTTP/1.1": 2,
		},
	}
	got := suite.analyzer.GetResults()
	suite.NotNil(got)
	suite.Equal(expected, got)
}

func TestAnalyzerTestSuite(t *testing.T) {
	suite.Run(t, new(AnalyzerTestSuite))
}