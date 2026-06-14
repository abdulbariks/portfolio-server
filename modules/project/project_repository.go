package project

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(project *Project) error {
	return r.db.Create(project).Error
}

func (r *Repository) GetAll() ([]Project, error) {
	var projects []Project
	err := r.db.Find(&projects).Error
	return projects, err
}

func (r *Repository) GetByID(id string) (Project, error) {
	var project Project
	err := r.db.First(&project, id).Error
	return project, err
}

func (r *Repository) Update(project *Project) error {
	return r.db.Save(project).Error
}

func (r *Repository) Delete(id string) error {
	return r.db.Delete(&Project{}, id).Error
}
