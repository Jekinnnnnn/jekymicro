package times

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGetRateByExtra(t *testing.T) {
	Convey("GetPermillageByExtra", t, func() {
		Convey("extra is zero", func() {
			So(GetPercentageByExtra(0), ShouldEqual, 100)
		})
		Convey("extra is negative", func() {
			So(GetPercentageByExtra(-10), ShouldEqual, 90)
		})
		Convey("extra is negative & less than -100", func() {
			So(GetPercentageByExtra(-105), ShouldEqual, 0)
		})
		Convey("extra is positive", func() {
			So(GetPercentageByExtra(5), ShouldEqual, 105)
		})
	})
}

func TestUint64TimesByRate(t *testing.T) {
	Convey("Uint64TimesByPercentage calculate with 100%", t, func() {
		Convey("rate less than 100", func() {
			So(Uint64TimesByPercentage(1, 99), ShouldEqual, 0)
		})
		Convey("rate equal 100", func() {
			So(Uint64TimesByPercentage(1, 100), ShouldEqual, 1)
		})
		Convey("case1: rate larger than 100", func() {
			So(Uint64TimesByPercentage(1, 105), ShouldEqual, 1)
		})
		Convey("case2: rate larger than 100", func() {
			So(Uint64TimesByPercentage(100, 105), ShouldEqual, 105)
		})
	})
}

func TestUint64TimesByExtraRate(t *testing.T) {
	Convey("Uint64TimesByExtraPercentage calculate with 100%", t, func() {
		Convey("extra less than 0", func() {
			So(Uint64TimesByExtraPercentage(1, -1), ShouldEqual, 0)
		})
		Convey("rate equal 0", func() {
			So(Uint64TimesByExtraPercentage(1, 0), ShouldEqual, 1)
		})
		Convey("case1: rate larger than 0", func() {
			So(Uint64TimesByExtraPercentage(1, 5), ShouldEqual, 1)
		})
		Convey("case2: rate larger than 0", func() {
			So(Uint64TimesByExtraPercentage(100, 5), ShouldEqual, 105)
		})
	})
}
