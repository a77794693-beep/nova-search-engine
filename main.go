package main

import (
	"database/sql"
	"encoding/base64"
	"html/template"
	"log"
	"net/http"
	"net/mail"
	"os"
	"sort"
	"strings"
	"unicode"

	"github.com/gorilla/csrf"
)

type Document struct {
	Title   string
	Content string
}

type SearchResult struct {
	Title   string
	Content string
	Score   int
}

var documents = []Document{
	{"Privacy by Design", "Privacy and security are important in modern technology."},
	{"Artificial Intelligence", "AI helps computers learn and solve problems."},
	{"Space Exploration", "Discover planets, stars and the universe."},
	{"NOVA Technology", "NOVA is building a new search experience."}, {
		Title:   "الذكاء الاصطناعي",
		Content: "الذكاء الاصطناعي هو تقنية تساعد أجهزة الكمبيوتر على التعلم وتحليل المعلومات وحل المشكلات.",
	},
	{
		Title:   "الفضاء والاستكشاف",
		Content: "استكشاف الفضاء يساعدنا على اكتشاف الكواكب والنجوم والمجرات وفهم الكون.",
	},
	{
		Title:   "تكنولوجيا NOVA",
		Content: "نوفا مشروع تقني يهدف إلى بناء محرك بحث ذكي وسريع وآمن يدعم اللغة العربية والإنجليزية.",
	},
	{
		Title:   "البرمجة",
		Content: "البرمجة هي عملية كتابة التعليمات والأوامر التي تجعل الكمبيوتر ينفذ المهام.",
	},
}

var page = template.Must(template.New("home").Parse(`
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>NOVA — Explore Beyond</title>

<style>
* {
    box-sizing: border-box;
    margin: 0;
    padding: 0;
}

body {
    min-height: 100vh;
    background:
        radial-gradient(ellipse at 50% 35%, #10264a 0%, transparent 55%),
        #050914;
    color: #f4f7ff;
    font-family: -apple-system, BlinkMacSystemFont, Arial, sans-serif;
    padding: 30px 22px;
}

header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    max-width: 1100px;
    margin: auto;
}

.logo {
    font-size: 28px;
    font-weight: 800;
    letter-spacing: 5px;
    color: #fff;
}

.logo span {
    color: #36aaff;
}
.brand-mark {
    display: inline-flex;
    align-items: center;
    gap: 18px;
}

.h-emblem {
    position: relative;
    width: 58px;
    height: 58px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-family: Georgia, serif;
    font-size: 55px;
    font-weight: bold;
    color: #eaf4ff;
    text-shadow: 0 0 12px #168fff, 0 0 25px #168fff;
}

.h-emblem::before {
    content: "";
    position: absolute;
    width: 72px;
    height: 27px;
    border: 2px solid #168fff;
    border-radius: 50%;
    transform: rotate(-35deg);
    box-shadow: 0 0 12px #168fff;
}

.brand-name {
    font-size: 28px;
    font-weight: 800;
    letter-spacing: 5px;
    color: #eaf4ff;
    text-shadow: 0 0 15px #168fff55;
}
.status {
    color: #8ba5c9;
    font-size: 12px;
    letter-spacing: 2px;
}

main {
    max-width: 850px;
    margin: 125px auto 0;
    text-align: center;
}

.tag {
    color: #42b5ff;
    font-size: 12px;
    letter-spacing: 4px;
    margin-bottom: 25px;
}

h1 {
    font-size: clamp(58px, 10vw, 100px);
    letter-spacing: 12px;
    font-weight: 800;
    text-shadow: 0 0 45px #168fff55;
}

.subtitle {
    color: #91a4c1;
    margin: 18px 0 42px;
    font-size: 17px;
}

.search-box {
    display: flex;
    gap: 10px;
    padding: 9px;
    border: 1px solid #244a78;
    background: #0d1729;
    border-radius: 18px;
    box-shadow: 0 0 35px #168fff20;
    transition: .25s;
}

.search-box:focus-within {
    border-color: #36aaff;
    box-shadow: 0 0 35px #168fff45;
}

input {
    flex: 1;
    min-width: 0;
    padding: 17px;
    background: transparent;
    border: 0;
    outline: none;
    color: white;
    font-size: 16px;
}

input::placeholder {
    color: #7186a5;
}

button {
    padding: 0 28px;
    border: 0;
    border-radius: 12px;
    color: white;
    font-size: 15px;
    font-weight: bold;
    background: linear-gradient(135deg, #168fff, #3867ff);
    cursor: pointer;
    transition: .2s;
}

button:hover {
    transform: translateY(-2px);
    box-shadow: 0 5px 25px #168fff66;
}

.hint {
    color: #7186a5;
    font-size: 12px;
    margin-top: 20px;
}

.results {
    margin-top: 65px;
    text-align: left;
}

.result {
    background: linear-gradient(145deg, #111e33, #0b1424);
    border: 1px solid #1c3453;
    padding: 24px;
    margin: 16px 0;
    border-radius: 16px;
    transition: .2s;
}

.result:hover {
    border-color: #328fe0;
    transform: translateY(-2px);
}

.result h3 {
    color: #64bdff;
    margin-bottom: 12px;
    font-size: 20px;
}

.result p {
    color: #b2c1d8;
    line-height: 1.8;
}

.score {
    display: inline-block;
    margin-top: 15px;
    color: #55b6ff;
    font-size: 12px;
}

footer {
    text-align: center;
    color: #526581;
    font-size: 12px;
    margin: 90px auto 20px;
}

@media (max-width: 600px) {
    main {
        margin-top: 90px;
    }

    .search-box {
        flex-direction: column;
    }

    button {
        padding: 16px;
    }

    h1 {
        letter-spacing: 7px;
    }
}
</style>
</head>

<body>

<header>
    <div class="brand-mark">
    <div class="h-emblem">H</div>
    <div class="brand-name">NOVA</div>
</div>
   <div class="status">
    {{if .IsLoggedIn}}
        <span>LOGGED IN</span>
        <form action="/logout" method="POST" style="display:inline;">
    {{.CSRFField}}
    <button type="submit">Sign Out</button>
</form>
    {{else}}
        <a href="/login">Sign In</a>
        <a href="/register">Create Account</a>
    {{end}}
</div>
</header>

<main>
    <div class="tag">THE NEXT SEARCH EXPERIENCE</div>

    <h1>NOVA</h1>

    <p class="subtitle">
     Explore beyond what you know.
    </p>

    <form class="search-box" action="/" method="GET">
        <input
            name="q"
            placeholder="Search anything..."
            value="{{.Query}}"
            autocomplete="off"
        >
        <button type="submit">Search ↗</button>
    </form>

    <p class="hint">
        Discover knowledge. Explore ideas. Think beyond.
    </p>

    <div class="results">
        {{range .Results}}
        <div class="result">
            <h3>{{.Title}}</h3>
            <p>{{.Content}}</p>
            <small class="score">
                Relevance: {{.Score}}
            </small>
        </div>
        {{else}}
        {{if .Query}}
        <p>No results found.</p>
        {{end}}
        {{end}}
    </div>
</main>

<footer>
    NOVA SEARCH ENGINE · BUILT FOR EXPLORATION
</footer>

</body>
</html>
`))

func normalize(text string) []string {
	text = strings.ToLower(text)

	replacer := strings.NewReplacer(
		"أ", "ا",
		"إ", "ا",
		"آ", "ا",
		"ى", "ي",
		"ة", "ه",
		"ؤ", "و",
		"ئ", "ي",
		"ـ", "",
	)

	text = replacer.Replace(text)

	return strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

func search(query string) []SearchResult {
	queryWords := normalize(query)
	var results []SearchResult

	for _, doc := range documents {
		titleWords := normalize(doc.Title)
		contentWords := normalize(doc.Content)

		score := 0

		for _, word := range queryWords {
			for _, titleWord := range titleWords {
				if word == titleWord {
					score += 5
				}
			}

			for _, contentWord := range contentWords {
				if word == contentWord {
					score += 2
				}
			}
		}

		if score > 0 {
			results = append(results, SearchResult{
				Title:   doc.Title,
				Content: doc.Content,
				Score:   score,
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}

func home(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		q := strings.TrimSpace(r.URL.Query().Get("q"))
		results := search(q)

		userID, err := getSessionUserID(db, r)
		isLoggedIn := err == nil && userID > 0

		data := struct {
			Query      string
			Results    []SearchResult
			IsLoggedIn bool
			CSRFField  template.HTML
		}{
			Query:      q,
			Results:    results,
			IsLoggedIn: isLoggedIn,
			CSRFField:  csrf.TemplateField(r),
		}

		if err := page.Execute(w, data); err != nil {
			http.Error(w, "Page error", http.StatusInternalServerError)
		}
	}
}

var loginPage = template.Must(template.ParseFiles("templates/login.html"))
var registerPage = template.Must(template.ParseFiles("templates/register.html"))

func renderRegister(w http.ResponseWriter, r *http.Request, errorMessage, successMessage string) {
	data := struct {
		Error     string
		Success   string
		CSRFField template.HTML
	}{
		Error:     errorMessage,
		Success:   successMessage,
		CSRFField: csrf.TemplateField(r),
	}

	if err := registerPage.Execute(w, data); err != nil {
		http.Error(w, "Page error", http.StatusInternalServerError)
	}
}

func register(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		renderRegister(w, r, "Invalid form.", "")
		return
	}

	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email || len(email) > 254 {
		renderRegister(w, r, "Please enter a valid email address.", "")
		return
	}

	if password != confirmPassword {
		renderRegister(w, r, "Passwords do not match.", "")
		return
	}

	passwordHash, err := hashPassword(password)
	if err != nil {
		renderRegister(w, r, "Password must be at least 8 characters and no more than 72 bytes.", "")
		return
	}

	_, err = createUser(db, email, passwordHash)
	if err != nil {
		renderRegister(w, r, "Could not create account. Email may already exist.", "")
		return
	}

	renderRegister(w, r, "", "Account created successfully! You can now sign in.")
}

func renderLogin(w http.ResponseWriter, r *http.Request, errorMessage string) {
	data := struct {
		Error     string
		CSRFField template.HTML
	}{
		Error:     errorMessage,
		CSRFField: csrf.TemplateField(r),
	}

	if err := loginPage.Execute(w, data); err != nil {
		http.Error(w, "Page error", http.StatusInternalServerError)
	}
}

func login(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		renderLogin(w, r, "Invalid form.")
		return
	}

	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	password := r.FormValue("password")

	if email == "" || password == "" || len(password) > 72 {
		renderLogin(w, r, "Invalid email or password.")
		return
	}

	userID, passwordHash, err := getUserByEmail(db, email)
	if err != nil || !checkPassword(passwordHash, password) {
		renderLogin(w, r, "Invalid email or password.")
		return
	}

	if err := createSession(db, userID, w, r); err != nil {
		http.Error(w, "Could not create session", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
func main() {
	encodedKey := os.Getenv("NOVA_CSRF_KEY")
	authKey, err := base64.StdEncoding.DecodeString(encodedKey)

	if err != nil || len(authKey) != 32 {
		log.Fatal("Invalid NOVA_CSRF_KEY: expected a valid 32-byte key")
	}

	mux := http.NewServeMux()
	db, err := openDatabase()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	loadedDocuments, err := loadDocuments(db)
	if err != nil {
		log.Fatal(err)
	}
	documents = loadedDocuments
	mux.HandleFunc("/", home(db))
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			renderLogin(w, r, "")
		case http.MethodPost:
			login(w, r, db)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			renderRegister(w, r, "", "")

		case http.MethodPost:
			register(w, r, db)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		deleteSession(db, w, r)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	log.Println("NOVA is running at http://localhost:8080")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("NOVA is running on port " + port)
	csrfHandler := csrf.Protect(
		authKey,
		csrf.Secure(false),
	)(mux)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = csrf.PlaintextHTTPRequest(r)
		csrfHandler.ServeHTTP(w, r)
	})

	log.Fatal(http.ListenAndServe(":"+port, handler))
}
