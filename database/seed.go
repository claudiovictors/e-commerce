package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	adminSeedEmail    = "admin@vestra.store"
	adminSeedPassword = "vestra2026"
	adminSeedName     = "Administrador"
)

func img(id string, w int) string {
	return fmt.Sprintf("https://images.unsplash.com/%s?q=80&w=%d&auto=format&fit=crop", id, w)
}

type seedImage struct {
	url      string
	position int
}

type seedVariant struct {
	size  string
	color string
	stock int
}

type seedProduct struct {
	name        string
	slug        string
	description string
	price       float64
	compare     float64
	category    string
	stock       int
	featured    bool
	sold        int
	images      []seedImage
	variants    []seedVariant
}

type seedCategory struct {
	name        string
	slug        string
	description string
	image       string
}

// Seed populates the database with initial categories, products and the
// default administrator account. It is safe to run multiple times.
func Seed(pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	categories := []seedCategory{
		{
			name:        "T-Shirts",
			slug:        "t-shirts",
			description: "Camisetas essenciais em algodão premium, cortes limpos e versáteis para o dia a dia.",
			image:       img("photo-1521572163474-6864f9cf17ab", 900),
		},
		{
			name:        "Tênis",
			slug:        "tenis",
			description: "Sneakers urbanos com construção durável e design atemporal para qualquer ocasião.",
			image:       img("photo-1542291026-7eec264c27ff", 900),
		},
		{
			name:        "Bonés",
			slug:        "bones",
			description: "Bonés clássicos e modernos para completar o visual com personalidade.",
			image:       img("photo-1521369909029-2afed882baee", 900),
		},
	}

	products := []seedProduct{
		{
			name:        "Essential Crew T-Shirt",
			slug:        "essential-crew-t-shirt",
			description: "Camiseta essencial em algodão penteado 180g, com corte regular e gola canelada reforçada. Um básico atemporal que combina com tudo.",
			price:       12900,
			category:    "T-Shirts",
			stock:       42,
			featured:    true,
			sold:        120,
			images: []seedImage{
				{img("photo-1583743814966-8936f5b7be1a", 1200), 0},
				{img("photo-1521572163474-6864f9cf17ab", 1200), 1},
				{img("photo-1523381210434-271e8be1f52b", 1200), 2},
			},
			variants: []seedVariant{
				{"P", "Preto", 8}, {"M", "Preto", 10}, {"G", "Preto", 8}, {"GG", "Preto", 5},
				{"P", "Branco", 6}, {"M", "Branco", 5}, {"G", "Branco", 7}, {"GG", "Branco", 4},
			},
		},
		{
			name:        "Oversized Graphic Tee",
			slug:        "oversized-graphic-tee",
			description: "Camiseta oversized com estampa gráfica discreta nas costas. Confeccionada em malha de algodão 200g para cair bem no corpo.",
			price:       15900,
			compare:     19900,
			category:    "T-Shirts",
			stock:       35,
			featured:    true,
			sold:        85,
			images: []seedImage{
				{img("photo-1620799140408-edc6dcb6d633", 1200), 0},
				{img("photo-1562157873-818bc0726f68", 1200), 1},
			},
			variants: []seedVariant{
				{"P", "Preto", 6}, {"M", "Preto", 9}, {"G", "Preto", 8}, {"GG", "Preto", 5},
				{"M", "Cinza", 4}, {"G", "Cinza", 3},
			},
		},
		{
			name:        "Heavyweight Basic Tee",
			slug:        "heavyweight-basic-tee",
			description: "Camiseta heavyweight de 220g com toque firme e durabilidade superior. O modelo perfeito para quem valoriza qualidade no básico.",
			price:       14500,
			category:    "T-Shirts",
			stock:       28,
			sold:        64,
			images: []seedImage{
				{img("photo-1581655353564-df123a1eb820", 1200), 0},
				{img("photo-1571945153237-4929e783af4a", 1200), 1},
			},
			variants: []seedVariant{
				{"P", "Branco", 5}, {"M", "Branco", 7}, {"G", "Branco", 6}, {"GG", "Branco", 3},
				{"M", "Preto", 4}, {"G", "Preto", 3},
			},
		},
		{
			name:        "Relaxed Stripe Tee",
			slug:        "relaxed-stripe-tee",
			description: "Camiseta com listras finas e caimento relaxado. Malha macia de algodão com leve toque de elastano para conforto o dia inteiro.",
			price:       16900,
			compare:     21500,
			category:    "T-Shirts",
			stock:       20,
			sold:        41,
			images: []seedImage{
				{img("photo-1523381210434-271e8be1f52b", 1200), 0},
				{img("photo-1583743814966-8936f5b7be1a", 1200), 1},
			},
			variants: []seedVariant{
				{"P", "Azul-marinho", 4}, {"M", "Azul-marinho", 6}, {"G", "Azul-marinho", 4}, {"GG", "Azul-marinho", 2},
				{"M", "Branco", 2}, {"G", "Branco", 2},
			},
		},
		{
			name:        "Urban Runner",
			slug:        "urban-runner",
			description: "Sneaker urbano com entressola em espuma de alta densidade e cabedal respirável. Feito para acompanhar o ritmo da cidade.",
			price:       45000,
			compare:     52000,
			category:    "Tênis",
			stock:       24,
			featured:    true,
			sold:        96,
			images: []seedImage{
				{img("photo-1542291026-7eec264c27ff", 1200), 0},
				{img("photo-1549298916-b41d501d3772", 1200), 1},
			},
			variants: []seedVariant{
				{"39", "Preto", 3}, {"40", "Preto", 4}, {"41", "Preto", 5}, {"42", "Preto", 4}, {"43", "Preto", 3}, {"44", "Preto", 2},
				{"41", "Branco", 2}, {"42", "Branco", 3},
			},
		},
		{
			name:        "Court Classic Low",
			slug:        "court-classic-low",
			description: "Tênis de cano baixo inspirado no basquete clássico. Couro liso, solado emborrachado e design que nunca sai de moda.",
			price:       38000,
			category:    "Tênis",
			stock:       30,
			sold:        58,
			images: []seedImage{
				{img("photo-1608231387042-66d1773070a5", 1200), 0},
				{img("photo-1606107557195-0e29a4b5b4aa", 1200), 1},
			},
			variants: []seedVariant{
				{"39", "Branco", 4}, {"40", "Branco", 5}, {"41", "Branco", 6}, {"42", "Branco", 5}, {"43", "Branco", 4}, {"44", "Branco", 3},
				{"40", "Off-White", 1}, {"42", "Off-White", 2},
			},
		},
		{
			name:        "Street Canvas",
			slug:        "street-canvas",
			description: "Sneaker de lona resistente com acabamento clean. Leve, confortável e pronto para o uso diário.",
			price:       29900,
			compare:     34900,
			category:    "Tênis",
			stock:       18,
			sold:        47,
			images: []seedImage{
				{img("photo-1560769629-975ec94e6a86", 1200), 0},
				{img("photo-1556906781-9a412961c28c", 1200), 1},
			},
			variants: []seedVariant{
				{"39", "Branco", 3}, {"40", "Branco", 4}, {"41", "Branco", 4}, {"42", "Branco", 3}, {"43", "Branco", 2},
				{"41", "Preto", 1}, {"42", "Preto", 1},
			},
		},
		{
			name:        "Heritage Sneaker",
			slug:        "heritage-sneaker",
			description: "Sneaker com paleta sóbria e materiais premium. Um modelo de herança que envelhece bem com o uso.",
			price:       42500,
			category:    "Tênis",
			stock:       15,
			sold:        33,
			images: []seedImage{
				{img("photo-1539185441755-769473a23570", 1200), 0},
				{img("photo-1600185365926-3a2ce3cdb9eb", 1200), 1},
			},
			variants: []seedVariant{
				{"40", "Azul", 3}, {"41", "Azul", 4}, {"42", "Azul", 3}, {"43", "Azul", 2},
				{"41", "Branco", 1}, {"42", "Branco", 2},
			},
		},
		{
			name:        "City Low Top",
			slug:        "city-low-top",
			description: "Tênis de cano baixo minimalista para o cotidiano. Silhueta limpa, palmilha acolchoada e leveza em cada passo.",
			price:       35000,
			compare:     39000,
			category:    "Tênis",
			stock:       26,
			sold:        51,
			images: []seedImage{
				{img("photo-1595950653106-6c9ebd614d3a", 1200), 0},
				{img("photo-1600269452121-4f2416e55c28", 1200), 1},
			},
			variants: []seedVariant{
				{"39", "Preto", 4}, {"40", "Preto", 5}, {"41", "Preto", 5}, {"42", "Preto", 4}, {"43", "Preto", 3},
				{"41", "Cinza", 2}, {"42", "Cinza", 3},
			},
		},
		{
			name:        "Classic Cap",
			slug:        "classic-cap",
			description: "Boné clássico com aba curva e ajuste por tira traseira. Algodão premium com acabamento fosco e bordado discreto.",
			price:       8900,
			category:    "Bonés",
			stock:       60,
			featured:    true,
			sold:        132,
			images: []seedImage{
				{img("photo-1521369909029-2afed882baee", 1200), 0},
				{img("photo-1620327467532-6ebaca6273ed", 1200), 1},
			},
			variants: []seedVariant{
				{"Único", "Preto", 30}, {"Único", "Verde-oliva", 20}, {"Único", "Bege", 10},
			},
		},
		{
			name:        "Structured Dad Cap",
			slug:        "structured-dad-cap",
			description: "Dad cap estruturado com aba reta e toque suave. O acessório ideal para um visual casual descomplicado.",
			price:       9900,
			compare:     12900,
			category:    "Bonés",
			stock:       44,
			sold:        73,
			images: []seedImage{
				{img("photo-1575428652377-a2d80e2277fc", 1200), 0},
				{img("photo-1556306535-0f09a537f0a3", 1200), 1},
			},
			variants: []seedVariant{
				{"Único", "Bege", 20}, {"Único", "Preto", 24},
			},
		},
		{
			name:        "Five-Panel Cap",
			slug:        "five-panel-cap",
			description: "Boné de cinco painéis com perfil esportivo e moderno. Leve, com forro em mesh e ajuste por fivela.",
			price:       10900,
			category:    "Bonés",
			stock:       32,
			sold:        29,
			images: []seedImage{
				{img("photo-1588850561407-ed78c282e89b", 1200), 0},
				{img("photo-1611312449408-fcece27cdbb7", 1200), 1},
			},
			variants: []seedVariant{
				{"Único", "Cinza", 16}, {"Único", "Preto", 16},
			},
		},
		{
			name:        "Outdoor Trucker Cap",
			slug:        "outdoor-trucker-cap",
			description: "Trucker cap com painéis em mesh e aba estruturada. Pensado para o dia a dia e para a vida ao ar livre.",
			price:       9500,
			compare:     11900,
			category:    "Bonés",
			stock:       20,
			sold:        38,
			images: []seedImage{
				{img("photo-1620327467532-6ebaca6273ed", 1200), 0},
				{img("photo-1609921212028-bb5a28ba2b6b", 1200), 1},
			},
			variants: []seedVariant{
				{"Único", "Verde", 10}, {"Único", "Bege", 10},
			},
		},
	}

	// Categories
	catIDs := make(map[string]int64)
	catIDsByName := make(map[string]int64)
	for _, cat := range categories {
		var id int64
		err := pool.QueryRow(ctx, `
			INSERT INTO categories (name, slug, description, image)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (slug) DO UPDATE SET
				name = EXCLUDED.name,
				description = EXCLUDED.description,
				image = EXCLUDED.image,
				updated_at = now()
			RETURNING id`,
			cat.name, cat.slug, cat.description, cat.image,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("seed category %q: %w", cat.slug, err)
		}
		catIDs[cat.slug] = id
		catIDsByName[cat.name] = id
	}

	// Products
	for _, p := range products {
		catID, ok := catIDsByName[p.category]
		if !ok {
			return fmt.Errorf("seed product %q: categoria %q não encontrada", p.slug, p.category)
		}

		var id int64
		err := pool.QueryRow(ctx, `
			INSERT INTO products (name, slug, description, price, compare_price, category_id, stock, sold, status, featured)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true, $9)
			ON CONFLICT (slug) DO UPDATE SET
				name = EXCLUDED.name,
				description = EXCLUDED.description,
				price = EXCLUDED.price,
				compare_price = EXCLUDED.compare_price,
				category_id = EXCLUDED.category_id,
				stock = EXCLUDED.stock,
				featured = EXCLUDED.featured,
				updated_at = now()
			RETURNING id`,
			p.name, p.slug, p.description, p.price, p.compare, catID, p.stock, p.sold, p.featured,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("seed product %q: %w", p.slug, err)
		}

		for _, im := range p.images {
			_, err = pool.Exec(ctx, `
				INSERT INTO product_images (product_id, image, position)
				VALUES ($1, $2, $3)
				ON CONFLICT (product_id, position) DO UPDATE SET image = EXCLUDED.image`,
				id, im.url, im.position,
			)
			if err != nil {
				return fmt.Errorf("seed image for %q: %w", p.slug, err)
			}
		}

		for _, v := range p.variants {
			_, err = pool.Exec(ctx, `
				INSERT INTO product_variants (product_id, size, color, stock)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (product_id, size, color) DO UPDATE SET stock = EXCLUDED.stock`,
				id, v.size, v.color, v.stock,
			)
			if err != nil {
				return fmt.Errorf("seed variant for %q: %w", p.slug, err)
			}
		}
	}

	// Administrator
	var adminCount int
	err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM admins WHERE email = $1`, adminSeedEmail).Scan(&adminCount)
	if err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}
	if adminCount == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte(adminSeedPassword), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("seed admin hash: %w", err)
		}
		_, err = pool.Exec(ctx, `
			INSERT INTO admins (name, email, password_hash)
			VALUES ($1, $2, $3)`,
			adminSeedName, adminSeedEmail, string(hash),
		)
		if err != nil {
			return fmt.Errorf("seed admin: %w", err)
		}
	}

	log.Println("database: seed complete")
	return nil
}

// SeedAdminCredentials returns the default administrator credentials created by Seed.
func SeedAdminCredentials() (email, password string) {
	return adminSeedEmail, adminSeedPassword
}
