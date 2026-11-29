package routes

import (
	"html/template"
	"net/http"
)

func ThongKeHopDong() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/hopdong/thongke.html")
		if err != nil {
			http.Error(w, "Không thể tải trang thống kê: "+err.Error(), http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, nil)
	}
}