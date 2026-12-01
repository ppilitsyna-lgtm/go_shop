package middle

import (
	"net/http"
	"shop/secret"
	"strings"
)

func (m *Middle) Auth(acc string, next http.Handler) http.Handler {
	accessNum := access(acc)
	if accessNum == 1000 {
		panic("неизвестный уровень доступа: " + acc)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if accessNum >= 100 {
			next.ServeHTTP(w, r)
			return
		}
		usr, err := m.secret.Parse(secret.Token(r))
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if access(usr.Role) <= accessNum {
			next.ServeHTTP(w, r)
			return
		}
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("forbidden"))
	})
}

func access(name string) int {
	accessNum := 1000
	switch strings.ToLower(name) {
	case "*", "all", "full":
		accessNum = 100
	case "user", "users", "client":
		accessNum = 10
	case "admin", "admins", "root":
		accessNum = 1
	}
	return accessNum
}
