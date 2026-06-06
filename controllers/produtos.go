package controllers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/lucasbyte/go-clipse/db"
	"github.com/lucasbyte/go-clipse/models"
)

func Index(w http.ResponseWriter, r *http.Request) {
	todosOsProdutos := models.BuscaTodosOsProdutos()
	err := temp.ExecuteTemplate(w, "Index", todosOsProdutos)
	if err != nil {
		db.ConectDb()
		todosOsProdutos := models.BuscaTodosOsProdutos()
		temp.ExecuteTemplate(w, "Index", todosOsProdutos)
	}
}

func Plus(w http.ResponseWriter, r *http.Request) {
	todosOsProdutos := models.BuscaTodosOsProdutos()
	err := temp.ExecuteTemplate(w, "Produtos", todosOsProdutos)
	if err != nil {
		db.ConectDb()
		todosOsProdutos := models.BuscaTodosOsProdutos()
		temp.ExecuteTemplate(w, "Produtos", todosOsProdutos)
	}
}

func New(w http.ResponseWriter, r *http.Request) {
	temp.ExecuteTemplate(w, "New", nil)
}

func Update(w http.ResponseWriter, r *http.Request) {
	temp.ExecuteTemplate(w, "Update", nil)
}

func Delete(w http.ResponseWriter, r *http.Request) {
	todosOsProdutos := models.BuscaTodosOsProdutos()
	temp.ExecuteTemplate(w, "Delete", todosOsProdutos)
}

type productForm struct {
	descricao string
	peso      int
	codigo    int
	margem    int
}

func parseProductForm(r *http.Request) (productForm, bool) {
	var f productForm
	var err error
	f.descricao = strings.ToUpper(r.FormValue("descricao"))
	f.peso, err = strconv.Atoi(r.FormValue("peso"))
	if err != nil {
		log.Println("Erro na conversão do peso:", err)
		return f, false
	}
	f.margem, err = strconv.Atoi(r.FormValue("magem"))
	if err != nil {
		log.Println("Erro na conversão da margem:", err)
		return f, false
	}
	f.codigo, err = strconv.Atoi(r.FormValue("codigo"))
	if err != nil {
		log.Println("Erro na conversão do código:", err)
		return f, false
	}
	return f, true
}

func Insert(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		f, ok := parseProductForm(r)
		if ok {
			models.CriaNovoProduto(f.descricao, f.peso, f.codigo, f.margem, "user")
		}
	}
	http.Redirect(w, r, "/", http.StatusMovedPermanently)
}

func Edit(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		f, ok := parseProductForm(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusMovedPermanently)
			return
		}
		pluExist, err := models.ExisteProduto(f.codigo)
		if err != nil {
			log.Println("Erro ao verificar produto:", err)
		}
		if pluExist {
			models.EditProduct(f.descricao, f.peso, f.codigo, f.margem, "user")
		}
	}
	http.Redirect(w, r, "/", http.StatusMovedPermanently)
}

func Drop(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		for i := 0; i <= 200; i++ {
			formCod := r.FormValue(fmt.Sprintf("plu%d", i))
			if formCod != "" {
				codigo, err := strconv.Atoi(formCod)
				if err != nil {
					log.Println("Erro na conversão do código:", err)
					continue
				}
				models.DeletProduct(codigo)
			}
		}
	}
	http.Redirect(w, r, "/", http.StatusMovedPermanently)
}

func EnviarDados(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		models.ObterCodigosFaltantes()
	}
	http.Redirect(w, r, "/", http.StatusMovedPermanently)
}
