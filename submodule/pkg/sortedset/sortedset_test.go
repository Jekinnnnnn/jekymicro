package sortedset

import (
	"fmt"
	"testing"
)

type User struct {
	score uint64
	ts    int64
	id    string
}

func (u *User) Less(other interface{}) bool {
	rhs := other.(*User)
	if u.score > rhs.score {
		return true
	}
	if u.score == rhs.score && u.ts < rhs.ts {
		return true
	}
	return false
}

func (u *User) GetID() string {
	return u.id
}

func TestRank(t *testing.T) {
	user := make([]*User, 8)
	user[0] = &User{98, 123456, "a"}
	user[1] = &User{44, 123756, "b"}
	user[2] = &User{22, 163456, "c"}
	user[3] = &User{33, 323456, "d"}
	user[4] = &User{11, 193456, "e"}
	user[5] = &User{45, 124456, "f"}
	user[6] = &User{76, 123156, "g"}
	user[7] = &User{44, 223156, "h"}

	ss := New()
	for _, ele := range user {
		_ = ss.Insert(ele)
		// fmt.Println("rank =", rank)
	}

	a, _ := ss.Get("a")
	aUser := a.(*User)
	fmt.Println("id=", aUser.id, "ts=", aUser.ts, "score=", aUser.score)
	fmt.Println("==========================")

	loopFunc := func(value interface{}) {
		user := value.(*User)
		fmt.Println("id=", user.id, "ts=", user.ts, "score=", user.score)
	}
	ss.ForRange(1, ss.Len(), loopFunc)

	fmt.Println("==========================")
	topList, bottomList := ss.GetTopAndBottomByID("h", 1, 1)
	if len(topList) != 0 {
		for _, iUser := range topList {
			user := iUser.(*User)
			fmt.Println("id=", user.id, "ts=", user.ts, "score=", user.score)
		}
	}

	if len(bottomList) != 0 {
		for _, iUser := range bottomList {
			user := iUser.(*User)
			fmt.Println("id=", user.id, "ts=", user.ts, "score=", user.score)
		}
	}
	fmt.Println("==========================")
	ss.RemoveLastN(1, loopFunc)
	fmt.Println("==========================")
	ss.ForRange(1, ss.Len(), loopFunc)

}
