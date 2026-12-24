package crypto

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"testing/iotest"
)

// 超过单块长度的数据要能加解密还原，密文长度为整数块
func TestRsaLongData(t *testing.T) {
	pri, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 245, 246, 490, 1000} {
		in := bytes.Repeat([]byte("a"), n)
		c1, err1 := pubKeyByte(&pri.PublicKey, in, true)
		p1, err2 := priKeyByte(pri, c1, false)
		if err1 != nil || err2 != nil || !bytes.Equal(p1, in) || len(c1)%256 != 0 {
			t.Errorf("公钥加密 %d 字节: 密文 %d 字节, %v, %v", n, len(c1), err1, err2)
		}
		c2, err1 := priKeyByte(pri, in, true)
		p2, err2 := pubKeyByte(&pri.PublicKey, c2, false)
		if err1 != nil || err2 != nil || !bytes.Equal(p2, in) || len(c2)%256 != 0 {
			t.Errorf("私钥加密 %d 字节: 密文 %d 字节, %v, %v", n, len(c2), err1, err2)
		}
		// Reader 每次只返回 1 字节也要正确
		out := &bytes.Buffer{}
		if err := priKeyIO(pri, iotest.OneByteReader(bytes.NewReader(c1)), out, false); err != nil || !bytes.Equal(out.Bytes(), in) {
			t.Errorf("逐字节读取 %d 字节解密失败: %v", n, err)
		}
	}
}
