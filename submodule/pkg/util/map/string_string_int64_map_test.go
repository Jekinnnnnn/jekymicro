package _map

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestStringStringInt64MapDiff(t *testing.T) {
	Convey("StringStringInt64MapDiff after and before", t, func() {
		Convey("after diff before, after is empty or nil", func() {
			afterIsEmpty := make(map[string]map[string]int64)
			before := map[string]map[string]int64{
				"key1": {
					"subKey1": 10,
				},
			}
			target := map[string]map[string]int64{
				"key1": {
					"subKey1": -10,
				},
			}
			So(StringStringInt64MapDiff(afterIsEmpty, before), ShouldResemble, target)

			var afterIsNil map[string]map[string]int64
			So(func() { StringStringInt64MapDiff(afterIsNil, before) }, ShouldPanic)
		})
		Convey("after diff before, before is empty or nil", func() {
			after := map[string]map[string]int64{
				"key1": {
					"subKey1": 10,
				},
			}
			beforeIsEmpty := make(map[string]map[string]int64)
			target := map[string]map[string]int64{
				"key1": {
					"subKey1": 10,
				},
			}
			So(StringStringInt64MapDiff(after, beforeIsEmpty), ShouldResemble, target)

			var beforeIsNil map[string]map[string]int64
			So(StringStringInt64MapDiff(after, beforeIsNil), ShouldResemble, target)
		})
		Convey("after diff before, before and after not empty", func() {
			after := map[string]map[string]int64{
				"key1": {
					"subKey1": 10,
				},
			}
			before := map[string]map[string]int64{
				"key2": {
					"subKey2": 10,
				},
			}
			target := map[string]map[string]int64{
				"key1": {
					"subKey1": 10,
				},
				"key2": {
					"subKey2": -10,
				},
			}
			So(StringStringInt64MapDiff(after, before), ShouldResemble, target)
		})
		Convey("after diff before, before and after is empty", func() {
			after := make(map[string]map[string]int64)
			before := make(map[string]map[string]int64)
			target := make(map[string]map[string]int64)
			So(StringStringInt64MapDiff(after, before), ShouldResemble, target)
		})
		Convey("after diff before, before and after is nil", func() { // outside should make after, otherwise result is nil
			var after map[string]map[string]int64
			var before map[string]map[string]int64
			var targetNotInit map[string]map[string]int64
			So(StringStringInt64MapDiff(after, before), ShouldResemble, targetNotInit)

			targetInit := make(map[string]map[string]int64)
			So(StringStringInt64MapDiff(after, before), ShouldNotResemble, targetInit)
		})
	})
}

func TestStringStringInt64MapMerge(t *testing.T) {
	Convey("StringStringInt64MapMerge maps", t, func() {
		Convey("maps is nil", func() {
			var maps []map[string]map[string]int64
			target := make(map[string]map[string]int64)
			So(StringStringInt64MapMerge(maps), ShouldResemble, target)
		})
		Convey("maps is empty", func() {
			maps := make([]map[string]map[string]int64, 0)
			target := make(map[string]map[string]int64)
			So(StringStringInt64MapMerge(maps), ShouldResemble, target)
		})
		Convey("maps is single", func() {
			maps := []map[string]map[string]int64{
				{
					"key1": {
						"subKey1": 1,
					},
					"key2": {
						"subKey2": 2,
					},
				},
			}
			target := map[string]map[string]int64{
				"key1": {
					"subKey1": 1,
				},
				"key2": {
					"subKey2": 2,
				},
			}
			So(StringStringInt64MapMerge(maps), ShouldResemble, target)
		})
		Convey("maps is multiple", func() {
			maps := []map[string]map[string]int64{
				{
					"key1": {
						"subKey1": 1,
					},
				},
				{
					"key2": {
						"subKey2": 2,
					},
				},
			}
			target := map[string]map[string]int64{
				"key1": {
					"subKey1": 1,
				},
				"key2": {
					"subKey2": 2,
				},
			}
			So(StringStringInt64MapMerge(maps), ShouldResemble, target)
		})
	})
}
