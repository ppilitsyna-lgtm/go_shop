package middle

import "shop/secret"

type Middle struct {
	secret *secret.Secret
}

func New(secret *secret.Secret) *Middle {
	return &Middle{secret: secret}
}
