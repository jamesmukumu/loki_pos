package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	now := fake.Now()
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: &now,
		Password:        fake.Password(),
		Sex:             "rather not say",
		PhoneNumber:     fake.Unique().PhoneNumber(),
	}
})
