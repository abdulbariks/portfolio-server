package project

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateProject(p *Project) error            { return s.repo.Create(p) }
func (s *Service) GetAllProjects() ([]Project, error)        { return s.repo.GetAll() }
func (s *Service) GetProjectByID(id string) (Project, error) { return s.repo.GetByID(id) }
func (s *Service) UpdateProject(p *Project) error            { return s.repo.Update(p) }
func (s *Service) DeleteProject(id string) error             { return s.repo.Delete(id) }
