package handles

import (
	"net/http"
	"strconv"

	"shop/domain"
)

func (h *Handler) OrderList(w http.ResponseWriter, r *http.Request) {
	usr := h.user(r)
	if usr.Role == "admin" {
		http.Redirect(w, r, "/admin/orders", http.StatusSeeOther)
		return
	}
	orders, err := h.orders(r, `select id, user_id, status, created_at, total from orders where user_id = $1 order by id desc`, usr.Id)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.render(w, r, "orders.html", map[string]any{
		"Orders":  orders,
		"Created": r.URL.Query().Get("created") == "1",
	})
}

func (h *Handler) AdminOrderList(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orders(r, `select o.id, o.user_id, o.status, o.created_at, o.total, u.login
		from orders o join users u on u.id = o.user_id order by o.id desc`)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.render(w, r, "admin_orders.html", map[string]any{"Orders": orders})
}

func (h *Handler) orders(r *http.Request, query string, args ...any) ([]domain.Order, error) {
	rows, err := h.repo.Db.QueryContext(r.Context(), query, args...)
	if err != nil {
		return nil, err
	}
	var list []domain.Order
	for rows.Next() {
		var o domain.Order
		if len(args) == 0 {
			err = rows.Scan(&o.Id, &o.UserId, &o.Status, &o.CreatedAt, &o.Total, &o.Login)
		} else {
			err = rows.Scan(&o.Id, &o.UserId, &o.Status, &o.CreatedAt, &o.Total)
		}
		if err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, o)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range list {
		itemRows, e := h.repo.Db.QueryContext(r.Context(), `select coalesce(product_id, 0), product_name, price, qty, image
			from order_items where order_id = $1 order by id`, list[i].Id)
		if e != nil {
			return nil, e
		}
		for itemRows.Next() {
			var it domain.OrderItem
			if e = itemRows.Scan(&it.ProductId, &it.Name, &it.Price, &it.Quantity, &it.Image); e != nil {
				itemRows.Close()
				return nil, e
			}
			it.Sum = it.Price * it.Quantity
			list[i].Items = append(list[i].Items, it)
		}
		if e = itemRows.Err(); e != nil {
			itemRows.Close()
			return nil, e
		}
		itemRows.Close()
	}
	return list, nil
}

func (h *Handler) AdminOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	status := r.FormValue("status")
	allowed := map[string]bool{
		"Создан": true, "Принят в работу": true, "Изготавливается": true,
		"Готов к отправке": true, "Отправлен": true, "Завершён": true, "Отменён": true,
	}
	if err != nil || id < 1 || !allowed[status] {
		http.Error(w, "Некорректный заказ или статус", http.StatusBadRequest)
		return
	}
	if _, err = h.repo.Db.ExecContext(r.Context(), "update orders set status = $1 where id = $2", status, id); err != nil {
		h.fail(w, err)
		return
	}
	http.Redirect(w, r, "/admin/orders", http.StatusSeeOther)
}
