package main

import (
	"fmt"
)

type Ingredient struct {
	Name   string
	Amount float64
}

type Recipe struct {
	ID          int
	Title       string
	Description string
	Ingredients []*Ingredient
	Steps       []string
	Category    string
	PrepTime    int
}

type RecipeBook struct {
	Recipes []*Recipe
	NextID  int
}

func (rb *RecipeBook) create_recipe(title, desc, cat string, time int) *Recipe {
	rb.NextID++
	var recipe = &Recipe{
		ID:          rb.NextID,
		Title:       title,
		Description: desc,
		Category:    cat,
		PrepTime:    time,
	}
	rb.Recipes = append(rb.Recipes, recipe)
	fmt.Printf("Рецепт \"%s\" создан\n", title)
	return recipe
}

func (rb *RecipeBook) longest_recipe() *Recipe {
	l := rb.Recipes[0]
	for _, rec := range rb.Recipes {
		if rec.PrepTime > l.PrepTime {
			l = rec
		}
	}
	fmt.Printf("Самый долгий рецепт - %s, время подготовки: %d минут)\n", l.Title, l.PrepTime)
	return l
}

func (rb *RecipeBook) recipes_category(cat string) []*Recipe {
	var filter = make([]*Recipe, 0)
	for _, rec := range rb.Recipes {
		if rec.Category == cat {
			filter = append(filter, rec)
		}
	}
	fmt.Printf("Найдено %d рецептов в категории \"%s\":\n", len(filter), cat)
	for _, rec := range filter {
		fmt.Printf("- %s\n", rec.Title)
	}
	return filter
}

func main() {
	var book = RecipeBook{}
	var rec1 = book.create_recipe("салат Цезарь", "куринное филе, листья салата, помидоры, яйца", "закуски", 15)
	var rec2 = book.create_recipe("пицца Пепперони", "мука, колбаса, соус, сыр", "основное блюдо", 30)
	fmt.Printf("Название первого рецепта: %s\n", rec1.Title)
	fmt.Printf("Название второго рецепта: %s\n", rec2.Title)
	book.longest_recipe()
	book.recipes_category("основное блюдо")
}
