package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

func main() {
	SaveData1("./readme.txt", []byte("hello world"))
	SaveData2("./readme.txt", []byte("Hello World"))
}

// 就地更新文件
func SaveData1(path string, data []byte) error {
	fp, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0664)
	if err != nil {
		return err
	}
	defer fp.Close()

	_, err = fp.Write(data)
	if err != nil {
		return err
	}
	return fp.Sync() // fsync
}

// 创建随机数生成器
func randomInt(min, max int) int {
	if min >= max {
		panic("min must be less than max")
	}
	rand.New(rand.NewSource(time.Now().UnixNano()))
	return min + rand.Intn(max-min)
}

// 原子重命名
func SaveData2(path string, data []byte) error {
	tmp := fmt.Sprintf("%s.tmp.%d", path, randomInt(1, 100))
	fp, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0664)
	if err != nil {
		return err
	}
	defer func() {
		fp.Close()
		if err != nil {
			os.Remove(tmp)
		}
	}()

	_, err = fp.Write(data)
	if err != nil {
		return err
	}

	err = fp.Sync() // fsync
	if err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
