package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&InventoryWork{},
	&CommercialReconcile{},
	&InventoryRebuild{},
	&InventoryRetry{},
	&InventoryReconcile{},
	&Inspire{},
}
