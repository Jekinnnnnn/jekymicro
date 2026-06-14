package file

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMkdir(t *testing.T) {
	// tips: go test同go run会编译在临时目录，故无法生成在当前运行的真实目录
	path := GetCurrentAbPathByExecutable() + string(os.PathSeparator) + "log"
	t.Logf("path is %s", path)
	err := Mkdir(path)
	assert.Nil(t, err)
}
