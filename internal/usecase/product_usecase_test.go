package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lrce/products-api/internal/domain"
)

// fakeRepo es una implementación in-memory de domain.ProductRepository para los tests.
// Vive solo acá: no acopla los tests al repositorio real de infraestructura.
type fakeRepo struct {
	items map[string]domain.Product
	// forceErr permite simular un fallo de persistencia en cualquier método.
	forceErr error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{items: make(map[string]domain.Product)}
}

func (r *fakeRepo) Create(_ context.Context, p domain.Product) error {
	if r.forceErr != nil {
		return r.forceErr
	}
	r.items[p.ID] = p
	return nil
}

func (r *fakeRepo) GetByID(_ context.Context, id string) (domain.Product, error) {
	if r.forceErr != nil {
		return domain.Product{}, r.forceErr
	}
	p, ok := r.items[id]
	if !ok {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return p, nil
}

func (r *fakeRepo) List(_ context.Context) ([]domain.Product, error) {
	if r.forceErr != nil {
		return nil, r.forceErr
	}
	out := make([]domain.Product, 0, len(r.items))
	for _, p := range r.items {
		out = append(out, p)
	}
	return out, nil
}

func (r *fakeRepo) Update(_ context.Context, p domain.Product) error {
	if r.forceErr != nil {
		return r.forceErr
	}
	if _, ok := r.items[p.ID]; !ok {
		return domain.ErrProductNotFound
	}
	r.items[p.ID] = p
	return nil
}

func (r *fakeRepo) Delete(_ context.Context, id string) error {
	if r.forceErr != nil {
		return r.forceErr
	}
	if _, ok := r.items[id]; !ok {
		return domain.ErrProductNotFound
	}
	delete(r.items, id)
	return nil
}

// ptrStr y ptrFloat ayudan a construir punteros inline para los updates parciales.
func ptrStr(s string) *string     { return &s }
func ptrFloat(f float64) *float64 { return &f }

// --- Create ---

func TestCreate_Valido(t *testing.T) {
	repo := newFakeRepo()
	uc := NewProductUseCase(repo)

	got, err := uc.Create(context.Background(), "  Teclado  ", 99.9, 5)
	if err != nil {
		t.Fatalf("Create devolvió error inesperado: %v", err)
	}
	if got.ID == "" {
		t.Errorf("se esperaba un ID generado no vacío")
	}
	if got.CreatedAt.IsZero() {
		t.Errorf("se esperaba CreatedAt seteado, quedó zero value")
	}
	if got.Name != "Teclado" {
		t.Errorf("se esperaba el nombre recortado %q, se obtuvo %q", "Teclado", got.Name)
	}
	if got.Price != 99.9 || got.Stock != 5 {
		t.Errorf("price/stock no coinciden: price=%v stock=%v", got.Price, got.Stock)
	}
	// Debe haberse persistido vía el repo.
	stored, err := repo.GetByID(context.Background(), got.ID)
	if err != nil {
		t.Fatalf("el producto no se persistió: %v", err)
	}
	if stored.ID != got.ID {
		t.Errorf("el producto persistido no coincide con el devuelto")
	}
}

func TestCreate_IDsUnicos(t *testing.T) {
	repo := newFakeRepo()
	uc := NewProductUseCase(repo)

	a, err := uc.Create(context.Background(), "A", 1, 0)
	if err != nil {
		t.Fatalf("Create A falló: %v", err)
	}
	b, err := uc.Create(context.Background(), "B", 1, 0)
	if err != nil {
		t.Fatalf("Create B falló: %v", err)
	}
	if a.ID == b.ID {
		t.Errorf("se esperaban IDs únicos, ambos fueron %q", a.ID)
	}
}

func TestCreate_PrecioInvalido(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())

	for _, price := range []float64{0, -1, -99.5} {
		_, err := uc.Create(context.Background(), "Mouse", price, 1)
		if !errors.Is(err, domain.ErrInvalidPrice) {
			t.Errorf("price=%v: se esperaba ErrInvalidPrice, se obtuvo %v", price, err)
		}
	}
}

func TestCreate_NombreVacio(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())

	for _, name := range []string{"", "   ", "\t\n"} {
		_, err := uc.Create(context.Background(), name, 10, 1)
		if !errors.Is(err, domain.ErrEmptyName) {
			t.Errorf("name=%q: se esperaba ErrEmptyName, se obtuvo %v", name, err)
		}
	}
}

// --- Get ---

func TestGet_Existente(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())
	created, _ := uc.Create(context.Background(), "Monitor", 200, 3)

	got, err := uc.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get devolvió error: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("Get devolvió otro producto: %q vs %q", got.ID, created.ID)
	}
}

func TestGet_Inexistente(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())

	_, err := uc.Get(context.Background(), "no-existe")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("se esperaba ErrProductNotFound, se obtuvo %v", err)
	}
}

// --- List ---

func TestList(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())
	_, _ = uc.Create(context.Background(), "A", 1, 0)
	_, _ = uc.Create(context.Background(), "B", 2, 0)

	list, err := uc.List(context.Background())
	if err != nil {
		t.Fatalf("List devolvió error: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("se esperaban 2 productos, se obtuvieron %d", len(list))
	}
}

// --- Update parcial ---

func TestUpdate_SoloNombre(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())
	created, _ := uc.Create(context.Background(), "Viejo", 50, 2)

	got, err := uc.Update(context.Background(), created.ID, ptrStr("  Nuevo  "), nil)
	if err != nil {
		t.Fatalf("Update devolvió error: %v", err)
	}
	if got.Name != "Nuevo" {
		t.Errorf("se esperaba nombre %q, se obtuvo %q", "Nuevo", got.Name)
	}
	if got.Price != 50 {
		t.Errorf("el precio no debía cambiar, se obtuvo %v", got.Price)
	}
}

func TestUpdate_SoloPrecio(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())
	created, _ := uc.Create(context.Background(), "Item", 50, 2)

	got, err := uc.Update(context.Background(), created.ID, nil, ptrFloat(75.5))
	if err != nil {
		t.Fatalf("Update devolvió error: %v", err)
	}
	if got.Price != 75.5 {
		t.Errorf("se esperaba precio 75.5, se obtuvo %v", got.Price)
	}
	if got.Name != "Item" {
		t.Errorf("el nombre no debía cambiar, se obtuvo %q", got.Name)
	}
}

func TestUpdate_AmbosCampos(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())
	created, _ := uc.Create(context.Background(), "Old", 10, 1)

	got, err := uc.Update(context.Background(), created.ID, ptrStr("New"), ptrFloat(20))
	if err != nil {
		t.Fatalf("Update devolvió error: %v", err)
	}
	if got.Name != "New" || got.Price != 20 {
		t.Errorf("update de ambos campos falló: name=%q price=%v", got.Name, got.Price)
	}
}

func TestUpdate_PrecioInvalido(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())
	created, _ := uc.Create(context.Background(), "Item", 50, 2)

	_, err := uc.Update(context.Background(), created.ID, nil, ptrFloat(-5))
	if !errors.Is(err, domain.ErrInvalidPrice) {
		t.Errorf("se esperaba ErrInvalidPrice, se obtuvo %v", err)
	}
}

func TestUpdate_NombreVacio(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())
	created, _ := uc.Create(context.Background(), "Item", 50, 2)

	_, err := uc.Update(context.Background(), created.ID, ptrStr("   "), nil)
	if !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("se esperaba ErrEmptyName, se obtuvo %v", err)
	}
}

func TestUpdate_Inexistente(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())

	_, err := uc.Update(context.Background(), "no-existe", ptrStr("X"), nil)
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("se esperaba ErrProductNotFound, se obtuvo %v", err)
	}
}

// --- Delete ---

func TestDelete_Existente(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())
	created, _ := uc.Create(context.Background(), "Borrar", 10, 1)

	if err := uc.Delete(context.Background(), created.ID); err != nil {
		t.Fatalf("Delete devolvió error: %v", err)
	}
	if _, err := uc.Get(context.Background(), created.ID); !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("el producto debía estar eliminado, Get devolvió %v", err)
	}
}

func TestDelete_Inexistente(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())

	err := uc.Delete(context.Background(), "no-existe")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("se esperaba ErrProductNotFound, se obtuvo %v", err)
	}
}

// Sanity check: el ID generado debe tener la forma de un UUIDv4 (36 chars con guiones).
func TestGeneratedID_FormatoUUID(t *testing.T) {
	uc := NewProductUseCase(newFakeRepo())
	created, _ := uc.Create(context.Background(), "X", 1, 0)

	if len(created.ID) != 36 || strings.Count(created.ID, "-") != 4 {
		t.Errorf("el ID no parece un UUIDv4: %q", created.ID)
	}
}
