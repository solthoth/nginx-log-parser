package reader

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type FileReaderTestSuite struct {
	suite.Suite
	reader *FileReader
}

func (suite *FileReaderTestSuite) SetupTest() {
	suite.reader = NewFileReader("test.log")
}

func (suite *FileReaderTestSuite) TestFileReader_Read() {
	expected := []string{
		`{"time": "17/May/2015:08:05:32 +0000", "remote_ip": "127.0.0.1"}`,
		`{"time": "18/May/2015:08:05:32 +0000", "remote_ip": "192.168.0.1"}`,
	}
	data, err := suite.reader.Read()
	suite.Equal(nil, err)
	suite.Equal(expected, data)
}

func TestFileReader(t *testing.T) {
	suite.Run(t, new(FileReaderTestSuite))
}