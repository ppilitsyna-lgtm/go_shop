package handles

import (
	"log"
	"net/http"
	"shop/domain"
	"shop/secret"
)

func (h *Handler) user(r *http.Request) domain.User {
	usr, _ := h.secret.Parse(secret.Token(r))
	return usr
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, page string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	if usr, err := h.secret.Parse(secret.Token(r)); err == nil {
		data["User"] = usr
	}

	if err := h.tpl.ExecuteTemplate(w, page, data); err != nil {
		log.Println(err)
	}
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
}
