# Forum Application

Forum web pour les kiffeurs qui sont nostalgiques de l'interface Windows 95 🫵🫵🫵

## Aperçu

![Aperçu du forum](aperçu.png)

## Objectifs du projet

La consigne du projet était de > créer un forum web permettant :

- **Communication entre utilisateurs** : création de posts et commentaires
- **Association de catégories aux posts** : chaque post peut être associé à une ou plusieurs catégories (topics)
- **Likes et dislikes** : système de réactions sur les posts et commentaires
- **Filtrage des posts** : par catégories, posts créés, et posts likés

## Packages autorisés

- Tous les packages standard Go
- **sqlite3** : `github.com/mattn/go-sqlite3`
- **bcrypt** : `golang.org/x/crypto` (pour le chiffrement des mots de passe)
- **uuid** : `github.com/google/uuid` (pour les identifiants uniques)

**Note** : Aucune bibliothèque ou framework frontend (React, Angular, Vue, etc.) n'est utilisé. Le frontend est développé en HTML/CSS/JavaScript vanilla.

## Démarrage rapide

### Prérequis

- Go 1.25.1+
- Docker & Docker Compose (recommandé)
- SQLite3 (pour développement local)

### Configuration

Créez un fichier `.env` à la racine du projet (voir `env.example`) :

```bash
PORT=8080
DB_PATH=./internal/database/forum.db

# OAuth (optionnel)
GOOGLE_CLIENT_ID=votre_google_client_id
GOOGLE_CLIENT_SECRET=votre_google_client_secret
GITHUB_CLIENT_ID=votre_github_client_id
GITHUB_CLIENT_SECRET=votre_github_client_secret
OAUTH_REDIRECT_BASE_URL=http://localhost:8080
```

### Avec Docker (Recommandé)

```bash
# Construire et démarrer l'application
docker-compose up --build

# Ou utiliser Make
make build    # Construire l'image Docker
make up       # Démarrer l'application
make down     # Arrêter l'application
make logs     # Voir les logs
make clean    # Nettoyer les conteneurs
```

Accès : http://localhost:8080

### Sans Docker

```bash
# Installer les dépendances
go mod download

# Créer le fichier .env (voir section Configuration)

# Démarrer l'application
go run main.go
```

Accès : http://localhost:8080

## Structure du projet

```
forum/
├── api/                    # Couche API (auth, posts, comments, topics, etc.)
├── internal/               # Packages internes
│   ├── context/            # Gestion du contexte des requêtes
│   ├── database/           # Couche base de données (SQLite)
│   ├── security/           # Sécurité (sessions, rate limiting, middleware)
│   ├── types/              # Modèles de données
│   └── utils/              # Utilitaires (validation, upload, cookies)
├── web/                    # Frontend
│   ├── app/                # Handlers d'application
│   ├── static/             # Assets statiques (CSS, JS, images, fonts)
│   └── template/           # Templates HTML
├── scripts/                # Scripts utilitaires
│   └── database/           # Scripts de base de données
├── tests/                  # Tests unitaires
├── docs/                   # Documentation complète
├── main.go                 # Point d'entrée
├── Dockerfile              # Configuration Docker
├── docker-compose.yml      # Orchestration Docker
└── go.mod                  # Dépendances Go
```

## Auteurs

- [@ramswed](https://github.com/ramswed)
- [@konixy](https://github.com/konixy)
- [@VergneElliot](https://github.com/VergneElliot)
