package parser

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type StringParserTestSuite struct {
	suite.Suite
	parser *StringParser
}

func (suite *StringParserTestSuite) SetupTest() {
	suite.parser = NewStringParser([]string{
		`{"time": "17/May/2015:08:05:32 +0000", "remote_ip": "127.0.0.1", "bytes": 0}`,
		`{"time": "18/May/2015:08:05:32 +0000", "remote_ip": "192.168.0.1", "bytes": 450}`,
	})
}

func (suite *StringParserTestSuite) TestStringParser_Parse() {
	got, err := suite.parser.Parse()
	suite.NoError(err)
	suite.Len(got, 2)
	suite.Equal("17/May/2015:08:05:32 +0000", got[0].Time)
	suite.Equal("127.0.0.1", got[0].RemoteIP)
	suite.Equal(0, got[0].BytesSent)
	suite.Equal("18/May/2015:08:05:32 +0000", got[1].Time)
	suite.Equal("192.168.0.1", got[1].RemoteIP)
	suite.Equal(450, got[1].BytesSent)
}

func TestStringParserTestSuite(t *testing.T) {
	suite.Run(t, new(StringParserTestSuite))
}