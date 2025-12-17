# Chargement des données de test

Ce dossier contient les scripts SQL pour charger des données de test dans la base de données du forum.

## Fichiers disponibles

- `data95.sql` : Script SQL contenant des données de test avec un thème Windows 95 nostalgique
  - 40 utilisateurs (1 admin, 39 users)
  - 12 topics Windows 95
  - 15 posts avec images
  - 20 commentaires
  - Likes/dislikes sur posts et commentaires

## Méthodes de chargement

### Méthode 1 : Script automatique (Recommandé)

```bash
# Depuis la racine du projet
./scripts/load-database.sh
```

Le script va :

- Vérifier que la base de données existe
- Vous demander confirmation si des données existent déjà
- Charger les données et afficher les statistiques

### Méthode 2 : Via Makefile

```bash
# Charger les données localement
make db-load

# Charger les données dans Docker
make db-load-docker
```

### Méthode 3 : Commande SQLite directe

```bash
# Localement
sqlite3 ./internal/database/forum.db < scripts/database/data95.sql

# Dans Docker
docker-compose exec forum sqlite3 /app/forum.db < /app/scripts/database/data95.sql
```

### Méthode 4 : Spécifier un chemin de base de données personnalisé

```bash
./scripts/load-database.sh /chemin/vers/ma/base.db
```

Ou avec la variable d'environnement :

```bash
DB_PATH=/chemin/vers/ma/base.db ./scripts/load-database.sh
```

## ⚠️ Attention

Le script SQL **supprime toutes les données existantes** avant d'insérer les nouvelles données. Assurez-vous de faire une sauvegarde si nécessaire :

```bash
# Sauvegarder la base de données
cp ./internal/database/forum.db ./internal/database/forum.db.backup
```

## Contenu des données de test

### Utilisateurs

- **Win95Lover** (admin) - `win95lover@retro.com`
- 39 autres utilisateurs avec des noms Windows 95 nostalgiques

### Topics

Les 12 topics Windows 95 prédéfinis :

- Interface & Design
- Classic Games
- Multimedia
- System & Performance
- Network & Internet
- Built-in Programs
- Customization
- Troubleshooting
- Hardware
- Nostalgia
- Emulation
- Community

### Posts

15 posts sur différents sujets Windows 95, certains avec des images dans `/uploads/`.

### Commentaires et réactions

20 commentaires et de nombreuses réactions (likes/dislikes) pour simuler une activité réaliste.

## Vérification

Après le chargement, vous pouvez vérifier les données :

```bash
# Compter les utilisateurs
sqlite3 ./internal/database/forum.db "SELECT COUNT(*) FROM users;"

# Voir les posts
sqlite3 ./internal/database/forum.db "SELECT id, title FROM posts LIMIT 5;"

# Voir les topics
sqlite3 ./internal/database/forum.db "SELECT name FROM topics;"
```

## Dépannage

### Erreur : "sqlite3 n'est pas installé"

```bash
# macOS
brew install sqlite3

# Ubuntu/Debian
sudo apt-get install sqlite3
```

### Erreur : "La base de données n'existe pas"

Lancez d'abord l'application une fois pour créer la base de données :

```bash
go run main.go
# Appuyez sur Ctrl+C après le démarrage
```

Ou créez-la manuellement :

```bash
sqlite3 ./internal/database/forum.db < internal/database/schema.sql
```

### Erreur : "Fichier SQL introuvable"

Assurez-vous d'exécuter le script depuis la racine du projet :

```bash
cd /chemin/vers/forum
./scripts/load-database.sh
```
