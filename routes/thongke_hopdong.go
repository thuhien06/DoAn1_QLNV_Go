package routes

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"net/http"
	"time"
)

type DongPhuLucThongKe struct {
	MaHD        string
	LoaiHopDong string
	TongPhuLuc  int
}

type ThongKeHopDongData struct {
	TongHopDong      int
	HopDongLaoDong   int
	HopDongKinhDoanh int
	HopDongVanHanh   int

	DangHieuLuc int
	SapHetHan   int
	DaHetHan    int

	ChuaXuLy         int
	ChoTaiKy         int
	DaTaiKy          int
	DaXacNhanKetThuc int

	NhanThangJSON template.JS
	SoHopDongJSON template.JS

	NhanThang          []string
	SoHopDongTheoThang []int

	DanhSachPhuLuc []DongPhuLucThongKe
}

func ThongKeHopDong(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := ThongKeHopDongData{}

		// 1. Tổng số hợp đồng
		err := db.QueryRow(`
			SELECT
				COUNT(*),
				COALESCE(SUM(nhom_hop_dong = 'lao_dong'), 0),
				COALESCE(SUM(nhom_hop_dong = 'kinh_doanh'), 0),
				COALESCE(SUM(nhom_hop_dong = 'van_hanh'), 0)
			FROM hopdong
		`).Scan(
			&data.TongHopDong,
			&data.HopDongLaoDong,
			&data.HopDongKinhDoanh,
			&data.HopDongVanHanh,
		)
		if err != nil {
			http.Error(w, "Lỗi thống kê tổng hợp đồng: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// 2. Tình trạng hợp đồng
		err = db.QueryRow(`
			SELECT
				COALESCE(SUM(
					ngay_bat_dau <= CURDATE()
					AND (ngay_ket_thuc IS NULL OR ngay_ket_thuc >= CURDATE())
				), 0),
				COALESCE(SUM(
					ngay_ket_thuc BETWEEN CURDATE()
					AND DATE_ADD(CURDATE(), INTERVAL 30 DAY)
				), 0),
				COALESCE(SUM(
					ngay_ket_thuc < CURDATE()
				), 0)
			FROM hopdong
		`).Scan(
			&data.DangHieuLuc,
			&data.SapHetHan,
			&data.DaHetHan,
		)
		if err != nil {
			http.Error(w, "Lỗi thống kê tình trạng hợp đồng: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// 3. Tình trạng xử lý
		err = db.QueryRow(`
			SELECT
				COALESCE(SUM(COALESCE(trang_thai_xu_ly, 'Chưa xử lý') = 'Chưa xử lý'), 0),
				COALESCE(SUM(trang_thai_xu_ly = 'Chờ tái ký'), 0),
				COALESCE(SUM(trang_thai_xu_ly = 'Đã tái ký'), 0),
				COALESCE(SUM(trang_thai_xu_ly = 'Đã xác nhận kết thúc'), 0)
			FROM hopdong
		`).Scan(
			&data.ChuaXuLy,
			&data.ChoTaiKy,
			&data.DaTaiKy,
			&data.DaXacNhanKetThuc,
		)
		if err != nil {
			http.Error(w, "Lỗi thống kê xử lý hợp đồng: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// 4. Thống kê hợp đồng được ký trong 6 tháng gần nhất
		now := time.Now()
		thangDau := time.Date(now.Year(), now.Month()-5, 1, 0, 0, 0, 0, time.Local)

		soLuongTheoThang := make(map[string]int)

		rows, err := db.Query(`
			SELECT
				DATE_FORMAT(ngay_ky, '%Y-%m') AS thang,
				COUNT(*) AS so_luong
			FROM hopdong
			WHERE ngay_ky >= ?
			  AND ngay_ky < DATE_ADD(LAST_DAY(CURDATE()), INTERVAL 1 DAY)
			GROUP BY DATE_FORMAT(ngay_ky, '%Y-%m')
			ORDER BY thang
		`, thangDau.Format("2006-01-02"))
		if err != nil {
			http.Error(w, "Lỗi thống kê theo tháng: "+err.Error(), http.StatusInternalServerError)
			return
		}

		for rows.Next() {
			var thang string
			var soLuong int

			if err := rows.Scan(&thang, &soLuong); err != nil {
				rows.Close()
				http.Error(w, "Lỗi đọc thống kê theo tháng: "+err.Error(), http.StatusInternalServerError)
				return
			}

			soLuongTheoThang[thang] = soLuong
		}

		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "Lỗi đọc dữ liệu theo tháng: "+err.Error(), http.StatusInternalServerError)
			return
		}
		rows.Close()

		for i := 0; i < 6; i++ {
			thang := thangDau.AddDate(0, i, 0)
			key := thang.Format("2006-01")

			data.NhanThang = append(data.NhanThang, thang.Format("01/2006"))
			data.SoHopDongTheoThang = append(data.SoHopDongTheoThang, soLuongTheoThang[key])
		}

		// 5. Tổng số phụ lục theo từng hợp đồng
		rowsPhuLuc, err := db.Query(`
			SELECT
				hd.ma_hd,
				COALESCE(hd.loai_hop_dong, ''),
				COUNT(pl.id) AS tong_phu_luc
			FROM hopdong hd
			LEFT JOIN phuluchopdong pl ON pl.id_hop_dong = hd.id
			GROUP BY hd.id, hd.ma_hd, hd.loai_hop_dong
			ORDER BY hd.id DESC
		`)
		if err != nil {
			http.Error(w, "Lỗi thống kê phụ lục: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer rowsPhuLuc.Close()

		for rowsPhuLuc.Next() {
			var item DongPhuLucThongKe

			if err := rowsPhuLuc.Scan(
				&item.MaHD,
				&item.LoaiHopDong,
				&item.TongPhuLuc,
			); err != nil {
				http.Error(w, "Lỗi đọc danh sách phụ lục: "+err.Error(), http.StatusInternalServerError)
				return
			}

			data.DanhSachPhuLuc = append(data.DanhSachPhuLuc, item)
		}

		if err := rowsPhuLuc.Err(); err != nil {
			http.Error(w, "Lỗi đọc danh sách phụ lục: "+err.Error(), http.StatusInternalServerError)
			return
		}

		nhanThangJSON, _ := json.Marshal(data.NhanThang)
		soHopDongJSON, _ := json.Marshal(data.SoHopDongTheoThang)

		data.NhanThangJSON = template.JS(nhanThangJSON)
		data.SoHopDongJSON = template.JS(soHopDongJSON)

		tmpl, err := template.ParseFiles("templates/hopdong/thongke.html")
		if err != nil {
			http.Error(w, "Lỗi tải trang thống kê: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Lỗi hiển thị thống kê: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}
}
