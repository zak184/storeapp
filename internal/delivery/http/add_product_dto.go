package httpdelivery

import "storeapp/internal/domain"

type CreateAddProductReq struct {
	ID    string `json:"produk_id"`
	SKU   string `json:"sku_produk"`
	Name  string `json:"nama_produk"`
	Price int64  `json:"harga_produk"`
	Stock int    `json:"stok_produk"`
}

// func ToAddProductDto(o []CreateAddProductReq) []*domain.Product {
// 	data := make([]*domain.Product, len(o))
// 	for _, d := range o {
// 		data = append(data, &domain.Product{
// 			ID:    d.ID,
// 			SKU:   d.SKU,
// 			Name:  d.Name,
// 			Price: d.Price,
// 			Stock: d.Stock,
// 		})
// 	}
// 	return data
// }

func ToAddProductDto(o []CreateAddProductReq) []*domain.Product {
	data := make([]*domain.Product, 0, len(o))
	for _, d := range o {
		data = append(data, &domain.Product{
			ID:    d.ID,
			SKU:   d.SKU,
			Name:  d.Name,
			Price: d.Price,
			Stock: d.Stock,
		})
	}
	return data
}

type CreateAddProductres struct {
	Status string `json:"status"`
}
