package service

import (
	"errors"
	"testing"

	"petunia/internal/model"

	"github.com/google/uuid"
)

type petOwnershipRepositoryStub struct {
	ownerID uuid.UUID
}

func (r petOwnershipRepositoryStub) Create(*model.Pet) error { return nil }
func (r petOwnershipRepositoryStub) FindByID(uuid.UUID) (*model.Pet, error) {
	return nil, nil
}
func (r petOwnershipRepositoryStub) FindByOwnerID(uuid.UUID) ([]model.Pet, error) {
	return nil, nil
}
func (r petOwnershipRepositoryStub) FindVisibleToUser(uuid.UUID) ([]model.Pet, error) {
	return nil, nil
}
func (r petOwnershipRepositoryStub) Save(*model.Pet) error  { return nil }
func (r petOwnershipRepositoryStub) Delete(uuid.UUID) error { return nil }
func (r petOwnershipRepositoryStub) AddOwner(*model.Pet, *model.User) error {
	return nil
}
func (r petOwnershipRepositoryStub) RemoveOwner(*model.Pet, *model.User) error {
	return nil
}
func (r petOwnershipRepositoryStub) IsOwner(_ uuid.UUID, userID uuid.UUID) (bool, error) {
	if r.ownerID == uuid.Nil {
		return false, errors.New("pet repository unavailable")
	}
	return r.ownerID == userID, nil
}

func TestCanAccessPetDocumentsRequiresPetOwnership(t *testing.T) {
	ownerID := uuid.New()
	otherUserID := uuid.New()
	petID := uuid.New()
	service := &uploadedFileService{petRepo: petOwnershipRepositoryStub{ownerID: ownerID}}
	document := &model.UploadedFile{
		OwnerID: petID, OwnerType: model.FileOwnerPet, Category: model.FileCategoryDocument,
		UploaderID: otherUserID,
	}

	if !service.CanAccess(document, ownerID) {
		t.Fatal("pet owner was denied access to the pet's document")
	}
	if service.CanAccess(document, otherUserID) {
		t.Fatal("unrelated user was allowed to access the pet's document")
	}
}
