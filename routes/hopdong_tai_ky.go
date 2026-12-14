package routes

import (
	"database/sql"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"qlnv/models"
)

func TaiKyHopDong(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil || id <= 0 {
			http.Error(w, "Mã hợp đồng không hợp lệ", http.StatusBadRequest)
			return
		}

		// =========================
		// GET: HIỂN THỊ FORM TÁI KÝ
		// =========================
		if r.Method == http.MethodGet {
			var hd models.HopDong

			query := `
				SELECT
					id,
					ma_hd,
					COALESCE(ma_nv, ''),
					COALESCE(nhom_hop_dong, ''),
					COALESCE(loai_hop_dong, ''),
					ngay_bat_dau,
					ngay_ket_thuc,
					ngay_ky,
					COALESCE(luong_co_ban, 0),
					COALESCE(phu_cap, 0),
					COALESCE(noi_dung, ''),
					COALESCE(ghi_chu, ''),
					COALESCE(trang_thai_xu_ly, 'Chưa xử lý'),
					COALESCE(doi_tac, ''),
					COALESCE(nguoi_dai_dien, ''),
					COALESCE(dia_chi_doi_tac, ''),
					COALESCE(gia_tri, 0),
					COALESCE(ten_phan_mem, ''),
					COALESCE(phuong_thuc_thanh_toan, '')
				FROM hopdong
				WHERE id = ?
			`

			err := db.QueryRow(query, id).Scan(
				&hd.ID,
				&hd.MaHD,
				&hd.MaNV,
				&hd.NhomHopDong,
				&hd.LoaiHopDong,
				&hd.NgayBatDau,
				&hd.NgayKetThuc,
				&hd.NgayKy,
				&hd.LuongCoBan,
				&hd.PhuCap,
				&hd.NoiDung,
				&hd.GhiChu,
				&hd.TrangThaiXuLy,
				&hd.DoiTac,
				&hd.NguoiDaiDien,
				&hd.DiaChiDoiTac,
				&hd.GiaTri,
				&hd.TenPhanMem,
				&hd.PhuongThucThanhToan,
			)

			if err != nil {
				http.Error(w, "Không tìm thấy hợp đồng", http.StatusNotFound)
				return
			}

			if hd.TrangThaiXuLy != "Chờ tái ký" {
				http.Error(w, "Hợp đồng chưa được xác nhận tái ký", http.StatusBadRequest)
				return
			}

			if hd.NhomHopDong != "lao_dong" &&
				hd.NhomHopDong != "kinh_doanh" &&
				hd.NhomHopDong != "van_hanh" {
				http.Error(w, "Nhóm hợp đồng không hợp lệ", http.StatusBadRequest)
				return
			}

			tmpl := template.Must(
				template.ParseFiles("templates/hopdong/tai_ky.html"),
			)

			data := struct {
				HopDong    models.HopDong
				NgayKy     string
				TrangNguon string
			}{
				HopDong:    hd,
				NgayKy:     time.Now().Format("2006-01-02"),
				TrangNguon: r.URL.Query().Get("trang_nguon"),
			}

			if err := tmpl.Execute(w, data); err != nil {
				http.Error(w, "Lỗi hiển thị form tái ký", http.StatusInternalServerError)
			}
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Phương thức không được hỗ trợ", http.StatusMethodNotAllowed)
			return
		}

		// =========================
		// POST: NHẬN DỮ LIỆU FORM
		// =========================
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Dữ liệu gửi lên không hợp lệ", http.StatusBadRequest)
			return
		}

		trangNguon := r.FormValue("trang_nguon")

		// Lấy nhóm hợp đồng từ DB, không tin nhóm do form gửi lên.
		var nhomHopDong string
		var trangThaiCu string

		err = db.QueryRow(`
			SELECT nhom_hop_dong, COALESCE(trang_thai_xu_ly, 'Chưa xử lý')
			FROM hopdong
			WHERE id = ?
		`, id).Scan(&nhomHopDong, &trangThaiCu)

		if err != nil {
			http.Error(w, "Không tìm thấy hợp đồng cũ", http.StatusNotFound)
			return
		}

		if trangThaiCu != "Chờ tái ký" {
			http.Error(w, "Hợp đồng không ở trạng thái chờ tái ký", http.StatusBadRequest)
			return
		}

		if nhomHopDong != "lao_dong" &&
			nhomHopDong != "kinh_doanh" &&
			nhomHopDong != "van_hanh" {
			http.Error(w, "Nhóm hợp đồng không hợp lệ", http.StatusBadRequest)
			return
		}

		loaiHopDong := strings.TrimSpace(r.FormValue("loai_hop_dong"))
		ngayBatDau := strings.TrimSpace(r.FormValue("ngay_bat_dau"))
		ngayKetThuc := strings.TrimSpace(r.FormValue("ngay_ket_thuc"))
		ngayKy := strings.TrimSpace(r.FormValue("ngay_ky"))
		noiDung := strings.TrimSpace(r.FormValue("noi_dung"))
		ghiChu := strings.TrimSpace(r.FormValue("ghi_chu"))

		if loaiHopDong == "" || ngayBatDau == "" || ngayKy == "" {
			http.Error(w, "Vui lòng nhập đầy đủ thông tin bắt buộc", http.StatusBadRequest)
			return
		}

		ngayBatDauParsed, err := time.Parse("2006-01-02", ngayBatDau)
		if err != nil {
			http.Error(w, "Ngày bắt đầu không hợp lệ", http.StatusBadRequest)
			return
		}

		if _, err := time.Parse("2006-01-02", ngayKy); err != nil {
			http.Error(w, "Ngày ký không hợp lệ", http.StatusBadRequest)
			return
		}

		var ketThuc interface{}

		if nhomHopDong == "lao_dong" && loaiHopDong == "Không xác định thời hạn" {
			ketThuc = nil
		} else {
			if ngayKetThuc == "" {
				http.Error(w, "Vui lòng nhập ngày kết thúc", http.StatusBadRequest)
				return
			}

			ngayKetThucParsed, err := time.Parse("2006-01-02", ngayKetThuc)
			if err != nil {
				http.Error(w, "Ngày kết thúc không hợp lệ", http.StatusBadRequest)
				return
			}

			if ngayKetThucParsed.Before(ngayBatDauParsed) {
				http.Error(w, "Ngày kết thúc phải sau hoặc bằng ngày bắt đầu", http.StatusBadRequest)
				return
			}

			ketThuc = ngayKetThuc
		}

		// =========================
		// DỮ LIỆU THEO NHÓM HỢP ĐỒNG
		// =========================

		var luongCoBan float64
		var phuCap interface{}
		var giaTri interface{}

		doiTac := strings.TrimSpace(r.FormValue("doi_tac"))
		nguoiDaiDien := strings.TrimSpace(r.FormValue("nguoi_dai_dien"))
		diaChiDoiTac := strings.TrimSpace(r.FormValue("dia_chi_doi_tac"))
		tenPhanMem := strings.TrimSpace(r.FormValue("ten_phan_mem"))
		phuongThucThanhToan := strings.TrimSpace(r.FormValue("phuong_thuc_thanh_toan"))

		if nhomHopDong == "lao_dong" {
			luongCoBan, err = strconv.ParseFloat(r.FormValue("luong_co_ban"), 64)
			if err != nil || luongCoBan < 0 {
				http.Error(w, "Lương cơ bản không hợp lệ", http.StatusBadRequest)
				return
			}

			if strings.TrimSpace(r.FormValue("phu_cap")) != "" {
				value, err := strconv.ParseFloat(r.FormValue("phu_cap"), 64)
				if err != nil || value < 0 {
					http.Error(w, "Phụ cấp không hợp lệ", http.StatusBadRequest)
					return
				}
				phuCap = value
			}
		} else {
			if doiTac == "" {
				http.Error(w, "Vui lòng nhập tên đối tác", http.StatusBadRequest)
				return
			}

			if nguoiDaiDien == "" || diaChiDoiTac == "" {
				http.Error(w, "Vui lòng nhập người đại diện và địa chỉ đối tác", http.StatusBadRequest)
				return
			}

			if phuongThucThanhToan == "" {
				http.Error(w, "Vui lòng nhập phương thức thanh toán", http.StatusBadRequest)
				return
			}

			if strings.TrimSpace(r.FormValue("gia_tri")) != "" {
				value, err := strconv.ParseFloat(r.FormValue("gia_tri"), 64)
				if err != nil || value < 0 {
					http.Error(w, "Giá trị hợp đồng không hợp lệ", http.StatusBadRequest)
					return
				}
				giaTri = value
			} else {
				http.Error(w, "Vui lòng nhập giá trị hợp đồng", http.StatusBadRequest)
				return
			}
		}

		// =========================
		// TẠO HỢP ĐỒNG MỚI
		// =========================
		tx, err := db.Begin()
		if err != nil {
			http.Error(w, "Không thể bắt đầu giao dịch", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		var maNV sql.NullString
		var nhomKiemTra, trangThaiKiemTra string

		err = tx.QueryRow(`
			SELECT ma_nv, nhom_hop_dong,
			       COALESCE(trang_thai_xu_ly, 'Chưa xử lý')
			FROM hopdong
			WHERE id = ?
			FOR UPDATE
		`, id).Scan(&maNV, &nhomKiemTra, &trangThaiKiemTra)

		if err != nil {
			http.Error(w, "Không tìm thấy hợp đồng cũ", http.StatusNotFound)
			return
		}

		if nhomKiemTra != nhomHopDong || trangThaiKiemTra != "Chờ tái ký" {
			http.Error(w, "Trạng thái hợp đồng đã thay đổi, vui lòng tải lại trang", http.StatusConflict)
			return
		}

		maHD, err := taoMaHD(tx)
		if err != nil {
			http.Error(w, "Không thể tạo mã hợp đồng mới", http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec(`
			INSERT INTO hopdong (
				ma_hd,
				ma_nv,
				nhom_hop_dong,
				loai_hop_dong,
				ngay_bat_dau,
				ngay_ket_thuc,
				ngay_ky,
				luong_co_ban,
				phu_cap,
				noi_dung,
				ghi_chu,
				doi_tac,
				nguoi_dai_dien,
				dia_chi_doi_tac,
				gia_tri,
				ten_phan_mem,
				phuong_thuc_thanh_toan,
				trang_thai_xu_ly
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'Chưa xử lý')
		`,
			maHD,
			func() interface{} {
				if maNV.Valid {
					return maNV.String
				}
				return nil
			}(),
			nhomHopDong,
			loaiHopDong,
			ngayBatDau,
			ketThuc,
			ngayKy,
			luongCoBan,
			phuCap,
			noiDung,
			ghiChu,
			doiTac,
			nguoiDaiDien,
			diaChiDoiTac,
			giaTri,
			tenPhanMem,
			phuongThucThanhToan,
		)

		if err != nil {
			http.Error(w, "Lỗi tạo hợp đồng mới: "+err.Error(), http.StatusInternalServerError)
			return
		}

		result, err := tx.Exec(`
			UPDATE hopdong
			SET trang_thai_xu_ly = 'Đã tái ký'
			WHERE id = ?
			  AND trang_thai_xu_ly = 'Chờ tái ký'
		`, id)

		if err != nil {
			http.Error(w, "Lỗi cập nhật hợp đồng cũ", http.StatusInternalServerError)
			return
		}

		affected, err := result.RowsAffected()
		if err != nil || affected != 1 {
			http.Error(w, "Không thể xác nhận tái ký hợp đồng cũ", http.StatusConflict)
			return
		}

		if err := tx.Commit(); err != nil {
			http.Error(w, "Không thể lưu hợp đồng tái ký", http.StatusInternalServerError)
			return
		}

		if trangNguon == "lich_su" {
			http.Redirect(w, r, "/hopdong/lich-su", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/hopdong/sap-het-han", http.StatusSeeOther)
		}
	}
}
