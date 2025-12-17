#!/bin/bash

# Script pour charger les données de test dans la base de données
# Usage: ./scripts/load-database.sh [chemin_vers_db]

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Déterminer le chemin de la base de données
if [ -n "$1" ]; then
    DB_PATH="$1"
elif [ -n "$DB_PATH" ]; then
    DB_PATH="$DB_PATH"
else
    DB_PATH="./internal/database/forum.db"
fi

# Chemin vers le script SQL
SQL_FILE="./scripts/database/data95.sql"

# Vérifier que sqlite3 est installé
if ! command -v sqlite3 &> /dev/null; then
    echo -e "${RED}❌ Erreur: sqlite3 n'est pas installé${NC}"
    echo "Installez sqlite3 pour continuer:"
    echo "  macOS: brew install sqlite3"
    echo "  Ubuntu/Debian: sudo apt-get install sqlite3"
    exit 1
fi

# Vérifier que le fichier SQL existe
if [ ! -f "$SQL_FILE" ]; then
    echo -e "${RED}❌ Erreur: Fichier SQL introuvable: $SQL_FILE${NC}"
    exit 1
fi

# Vérifier que la base de données existe
if [ ! -f "$DB_PATH" ]; then
    echo -e "${YELLOW}⚠️  La base de données n'existe pas: $DB_PATH${NC}"
    echo -e "${YELLOW}   Création de la base de données...${NC}"
    
    # Créer le répertoire si nécessaire
    mkdir -p "$(dirname "$DB_PATH")"
    
    # Initialiser la base de données en lançant l'application une fois
    echo -e "${YELLOW}   Lancement de l'application pour initialiser la base de données...${NC}"
    echo -e "${YELLOW}   (Appuyez sur Ctrl+C après le démarrage pour arrêter)${NC}"
    echo ""
    
    # Alternative: créer la base manuellement avec le schéma
    if [ -f "./internal/database/schema.sql" ]; then
        echo -e "${YELLOW}   Création de la base avec le schéma...${NC}"
        sqlite3 "$DB_PATH" < ./internal/database/schema.sql
        echo -e "${GREEN}✓ Base de données créée${NC}"
    else
        echo -e "${RED}❌ Impossible de créer la base de données automatiquement${NC}"
        echo "   Lancez d'abord l'application pour créer la base de données, puis réessayez."
        exit 1
    fi
fi

# Vérifier que la base de données est valide
if ! sqlite3 "$DB_PATH" "SELECT 1;" &> /dev/null; then
    echo -e "${RED}❌ Erreur: La base de données n'est pas valide: $DB_PATH${NC}"
    exit 1
fi

# Afficher les informations
echo -e "${GREEN}📊 Chargement des données de test${NC}"
echo -e "${YELLOW}Base de données: $DB_PATH${NC}"
echo -e "${YELLOW}Fichier SQL: $SQL_FILE${NC}"
echo ""

# Demander confirmation si la base contient déjà des données
USER_COUNT=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM users;" 2>/dev/null || echo "0")
if [ "$USER_COUNT" -gt "0" ]; then
    echo -e "${YELLOW}⚠️  Attention: La base de données contient déjà $USER_COUNT utilisateur(s)${NC}"
    echo -e "${YELLOW}   Le script SQL va SUPPRIMER toutes les données existantes${NC}"
    echo ""
    read -p "Voulez-vous continuer? (o/N): " -n 1 -r
    echo ""
    if [[ ! $REPLY =~ ^[OoYy]$ ]]; then
        echo -e "${YELLOW}❌ Opération annulée${NC}"
        exit 0
    fi
fi

# Charger les données
echo -e "${YELLOW}Chargement des données...${NC}"
if sqlite3 "$DB_PATH" < "$SQL_FILE"; then
    echo -e "${GREEN}✓ Données chargées avec succès!${NC}"
    echo ""
    
    # Afficher les statistiques
    echo -e "${GREEN}📈 Statistiques de la base de données:${NC}"
    echo -e "   Utilisateurs: $(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM users;")"
    echo -e "   Topics: $(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM topics;")"
    echo -e "   Posts: $(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM posts;")"
    echo -e "   Commentaires: $(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM comments;")"
    echo -e "   Likes sur posts: $(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM post_likes;")"
    echo -e "   Likes sur commentaires: $(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM comment_likes;")"
    echo ""
    echo -e "${GREEN}✅ Base de données prête!${NC}"
    echo ""
    echo -e "${YELLOW}💡 Conseil:${NC}"
    echo -e "   Vous pouvez maintenant démarrer l'application avec:"
    echo -e "   ${GREEN}go run main.go${NC}"
    echo -e "   ou"
    echo -e "   ${GREEN}docker-compose up${NC}"
else
    echo -e "${RED}❌ Erreur lors du chargement des données${NC}"
    exit 1
fi

