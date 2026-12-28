package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Business = factory.New(func(fake *factory.Faker) models.Business {
	return models.Business{Name: fake.Name(), Currency: "KES", Timezone: "Africa/Nairobi", Status: "active", EntitlementStatus: "provisional", AuthzRevision: 1}
})

var BusinessCode = factory.New(func(fake *factory.Faker) models.BusinessCode { return models.BusinessCode{} })

var UserGuideProgress = factory.New(func(fake *factory.Faker) models.UserGuideProgress {
	return models.UserGuideProgress{GuideKey: "workspace-welcome", Version: 1, StepKey: "welcome", Status: "in_progress"}
})

var Branch = factory.New(func(fake *factory.Faker) models.Branch {
	return models.Branch{Name: fake.Name(), Code: fake.Unique().UserName(), Timezone: "Africa/Nairobi", Status: "active"}
})

var Location = factory.New(func(fake *factory.Faker) models.Location {
	return models.Location{Name: fake.Name(), Code: fake.Unique().UserName(), Kind: "store", Status: "active"}
})

var Membership = factory.New(func(fake *factory.Faker) models.Membership {
	return models.Membership{Status: "active", AuthzRevision: 1}
})

var Permission = factory.New(func(fake *factory.Faker) models.Permission {
	return models.Permission{Key: fake.Unique().UserName(), Module: "test", Description: fake.Sentence()}
})

var Role = factory.New(func(fake *factory.Faker) models.Role {
	return models.Role{Key: fake.Unique().UserName(), Name: fake.Name(), Revision: 1}
})

var RolePermission = factory.New(func(fake *factory.Faker) models.RolePermission {
	return models.RolePermission{PermissionKey: "business.view"}
})

var RoleAssignment = factory.New(func(fake *factory.Faker) models.RoleAssignment { return models.RoleAssignment{} })

var Invitation = factory.New(func(fake *factory.Faker) models.Invitation {
	return models.Invitation{Email: fake.Unique().Email(), TokenDigest: fake.Unique().UserName(), Status: "pending", ExpiresAt: fake.Now().Add(48 * time.Hour), DeliveryStatus: "queued"}
})

var InvitationGrant = factory.New(func(fake *factory.Faker) models.InvitationGrant { return models.InvitationGrant{} })

var ApprovalPolicy = factory.New(func(fake *factory.Faker) models.ApprovalPolicy {
	return models.ApprovalPolicy{Operation: "adjustments.approve", Independent: true, Revision: 1}
})

var Approval = factory.New(func(fake *factory.Faker) models.Approval {
	return models.Approval{Operation: "adjustments.approve", DocumentRef: fake.Unique().UserName(), DocumentRevision: 1, PolicyRevision: 1, Status: "pending", Reason: fake.Sentence()}
})

var AuditEvent = factory.New(func(fake *factory.Faker) models.AuditEvent {
	return models.AuditEvent{Operation: "test.event", ResourceType: "business", ResourceRef: fake.Unique().UserName(), Reason: fake.Sentence(), Changes: "{}", CorrelationID: fake.Unique().UserName()}
})
