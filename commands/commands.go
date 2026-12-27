package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&InventoryWork{},
	&InventoryReconcile{},
	&Inspire{},
}
