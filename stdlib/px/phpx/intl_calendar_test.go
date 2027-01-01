//go:build phpx

package phpx

import "testing"

func TestIntlCalendarConversions(t *testing.T) {
	cases := []struct {
		calendar int
		gy, gm   int
		gd       int
		cy, cm   int
		cd       int
	}{
		{intlCalPersian, 2024, 3, 20, 1403, 1, 1},
		{intlCalPersian, 1000, 1, 1, 378, 10, 11},
		{intlCalPersian, 9999, 12, 31, 9378, 10, 10},
		{intlCalIslamicCivil, 2024, 3, 11, 1445, 9, 1},
		{intlCalIslamicCivil, 1000, 1, 1, 390, 1, 15},
		{intlCalIslamicCivil, 9999, 12, 31, 9666, 4, 2},
		{intlCalIslamicUmmAlQura, 2024, 3, 11, 1445, 9, 1},
		{intlCalIslamicUmmAlQura, 1882, 11, 12, 1300, 1, 1},
		{intlCalIslamicUmmAlQura, 2174, 11, 25, 1600, 12, 30},
	}
	for _, tc := range cases {
		cy, cm, cd, ok := intlCalendarFromGregorian(tc.calendar, tc.gy, tc.gm, tc.gd)
		if !ok || cy != tc.cy || cm != tc.cm || cd != tc.cd {
			t.Errorf("fromGregorian(%d, %d-%02d-%02d) = %d-%02d-%02d %v, want %d-%02d-%02d",
				tc.calendar, tc.gy, tc.gm, tc.gd, cy, cm, cd, ok, tc.cy, tc.cm, tc.cd)
		}
		gy, gm, gd, ok := intlCalendarToGregorian(tc.calendar, tc.cy, tc.cm, tc.cd)
		if !ok || gy != tc.gy || gm != tc.gm || gd != tc.gd {
			t.Errorf("toGregorian(%d, %d-%02d-%02d) = %d-%02d-%02d %v, want %d-%02d-%02d",
				tc.calendar, tc.cy, tc.cm, tc.cd, gy, gm, gd, ok, tc.gy, tc.gm, tc.gd)
		}
	}
}

func TestIntlCalendarRejectsInvalidDates(t *testing.T) {
	if _, _, _, ok := intlCalendarToGregorian(intlCalPersian, 1400, 12, 30); ok {
		t.Error("Persian non-leap 1400-12-30 accepted")
	}
	if _, _, _, ok := intlCalendarToGregorian(intlCalPersian, 1402, 13, 1); ok {
		t.Error("Persian month 13 accepted")
	}
	if _, _, _, ok := intlCalendarToGregorian(intlCalIslamicCivil, 1445, 9, 31); ok {
		t.Error("civil Hijri day 31 accepted")
	}
	if _, _, _, ok := intlCalendarToGregorian(intlCalIslamicUmmAlQura, 1445, 9, 31); ok {
		t.Error("Umm al-Qura day 31 accepted")
	}
}
