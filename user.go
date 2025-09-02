package user

import "fmt"

// Définition de la structure User avec des champs privés
type User struct {
	name  string
	age   int
	email string
	city  string
}

// Constructeur pour créer un nouvel utilisateur
func NewUser(name, email, city string, age int) *User {
	return &User{
		name:  name,
		email: email,
		city:  city,
		age:   age,
	}
}

// Getter pour le nom
func (u *User) GetName() string {
	return u.name
}

// Setter pour le nom
func (u *User) SetName(name string) {
	u.name = name
}

// Getter pour l'âge
func (u *User) GetAge() int {
	return u.age
}

// Setter pour l'âge
func (u *User) SetAge(age int) {
	u.age = age
}

// Getter pour l'email
func (u *User) GetEmail() string {
	return u.email
}

// Setter pour l'email
func (u *User) SetEmail(email string) {
	u.email = email
}

// Méthode pour afficher les infos
func (u *User) Display() {
	fmt.Printf("Nom : %s\nEmail : %s\nVille : %s\nÂge : %d\n", u.name, u.email, u.city, u.age)
}

// Méthode pour vérifier la majorité
func (u *User) IsAdult() bool {
	return u.age >= 18
}
