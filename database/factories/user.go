package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: fake.Now(),
		Password:        fake.Password(),
		Sex:             "rather not say",
		PhoneNumber:     fake.Unique().PhoneNumber(),
	}
})
