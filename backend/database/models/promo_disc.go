package models

import (
	"database/sql"
	"fmt"
)

type Coupon struct {
	ID         int     `db:"id"`
	CouponCode string  `db:"coupon_code"`
	CouponName string  `db:"coupon_name"`
	Disc       float64 `db:"disc"`
	DiscType   int     `db:"disc_type"`
}

func GetActiveCoupons(db *sql.DB) (map[int]Coupon, error) {
	rows, err := db.Query(`SELECT coupon_code, coupon_name, disc, disc_type, id FROM promo_disc WHERE status = 1`)
	if err != nil {
		return nil, fmt.Errorf("failed to query promo_disc table: %v", err)
	}
	defer rows.Close()

	coupons := make(map[int]Coupon)

	for rows.Next() {
		var coupon Coupon
		err := rows.Scan(&coupon.CouponCode, &coupon.CouponName, &coupon.Disc, &coupon.DiscType, &coupon.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}
		coupons[coupon.ID] = coupon
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %v", err)
	}

	return coupons, nil
}

func GetActiveCouponsJSON(db *sql.DB) ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT coupon_code, coupon_name, disc, disc_type, id FROM promo_disc WHERE status = 1`)
	if err != nil {
		return nil, fmt.Errorf("failed to query promo_disc table: %v", err)
	}
	defer rows.Close()

	jsonData, err := ConvertRowsToJSONArray(rows)
	if err != nil {
		return nil, err
	}

	return jsonData, nil
}
