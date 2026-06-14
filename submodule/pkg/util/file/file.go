package file

import (
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

var osType string
var pathSeparator string

const WINDOWS = "windows"

func init() {
	osType = runtime.GOOS
	if os.IsPathSeparator('\\') {
		pathSeparator = "\\"
	} else {
		pathSeparator = "/"
	}
}

func Mkdir(createDir string) (err error) {
	s := strings.Split(createDir, pathSeparator)
	startIndex := 0
	dir := ""
	if s[0] == "" {
		startIndex = 1
	} else {
		dir, _ = os.Getwd() //当前的目录
	}
	for i := startIndex; i < len(s); i++ {
		var d string
		if osType == WINDOWS && filepath.IsAbs(createDir) {
			d = strings.Join(s[startIndex:i+1], pathSeparator)
		} else {
			d = dir + pathSeparator + strings.Join(s[startIndex:i+1], pathSeparator)
		}
		if _, e := os.Stat(d); os.IsNotExist(e) {
			err = os.Mkdir(d, os.ModePerm) //在当前目录下生成md目录
			if err != nil {
				break
			}
		}
	}

	return err
}

func GetCurrentAbPathByExecutable() string {
	exePath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	res, _ := filepath.EvalSymlinks(filepath.Dir(exePath))
	return res
}

func GetTargetAbsPath(target string) string {
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(GetCurrentAbPathByExecutable(), target)
}

func IsExists(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		return os.IsExist(err)
	}
	return true
}

type targetFiles struct {
	FilePaths  []string
	regexList  []string
	ignoreDirs []string
}

func NewTargetFiles(regexList, ignoreDirs []string) *targetFiles {
	return &targetFiles{
		FilePaths:  []string{},
		regexList:  regexList,
		ignoreDirs: ignoreDirs,
	}
}

func (tf *targetFiles) FindFile(path string) error {
	fileInfos, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	separator := string(os.PathSeparator)
	for _, fileInfo := range fileInfos {
		currentFileName := fileInfo.Name()
		currentFilePath := path + separator + currentFileName

		if fileInfo.IsDir() {
			if tf.isIgnoreDir(currentFileName) {
				continue
			}
			err = tf.FindFile(currentFilePath)
			if err != nil {
				return err
			}
		} else {
			if tf.isMatchRegex(currentFileName) {
				tf.FilePaths = append(tf.FilePaths, currentFilePath)
			}
		}
	}

	return nil
}

func (tf *targetFiles) isIgnoreDir(dirName string) bool {
	for _, str := range tf.ignoreDirs {
		if str == dirName {
			return true
		}
	}
	return false
}

func (tf *targetFiles) isMatchRegex(str string) bool {
	for _, regex := range tf.regexList {
		isIn, err := regexp.MatchString(regex, str)
		if err != nil {
			log.Fatalf("egexp.MatchString err : %v", err)
		}
		if isIn {
			return true
		}
	}
	return false
}

func GetCurrentPath() (string, error) {
	file, err := exec.LookPath(os.Args[0])
	if err != nil {
		return "", err
	}
	path, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	i := strings.LastIndex(path, string(os.PathSeparator))
	if i < 0 {
		return "", errors.New(`error: Can't find "/" or "\"`)
	}
	return path[0 : i+1], nil
}
