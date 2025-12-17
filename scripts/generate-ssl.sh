#!/bin/bash

# SSL Certificate Generation Script for Forum
# This script generates self-signed certificates for development
# and provides instructions for production certificates

set -e  # Exit on any error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
SSL_DIR="ssl"
CERT_FILE="cert.pem"
KEY_FILE="key.pem"
CSR_FILE="cert.csr"
CONFIG_FILE="ssl.conf"
DOMAIN="localhost"
VALIDITY_DAYS=365

echo -e "${BLUE}🔒 Forum SSL Certificate Generator${NC}"
echo "=================================="

# Create SSL directory
mkdir -p "$SSL_DIR"
cd "$SSL_DIR"

echo -e "${YELLOW}📁 Created SSL directory: $(pwd)${NC}"

# Function to generate self-signed certificate
generate_self_signed() {
    echo -e "${YELLOW}🔧 Generating self-signed certificate...${NC}"
    
    # Create OpenSSL configuration file
    cat > "$CONFIG_FILE" << EOF
[req]
default_bits = 2048
prompt = no
distinguished_name = req_distinguished_name
req_extensions = v3_req

[req_distinguished_name]
C=US
ST=State
L=City
O=Forum Development
OU=IT Department
CN=$DOMAIN
emailAddress=admin@$DOMAIN

[v3_req]
basicConstraints = CA:FALSE
keyUsage = nonRepudiation, digitalSignature, keyEncipherment
subjectAltName = @alt_names

[alt_names]
DNS.1 = $DOMAIN
DNS.2 = localhost
DNS.3 = 127.0.0.1
IP.1 = 127.0.0.1
IP.2 = ::1
EOF

    echo -e "${GREEN}✅ Created OpenSSL configuration${NC}"
    
    # Generate private key
    echo -e "${YELLOW}🔑 Generating private key (2048-bit RSA)...${NC}"
    openssl genrsa -out "$KEY_FILE" 2048
    echo -e "${GREEN}✅ Private key generated: $KEY_FILE${NC}"
    
    # Generate certificate signing request
    echo -e "${YELLOW}📝 Generating certificate signing request...${NC}"
    openssl req -new -key "$KEY_FILE" -out "$CSR_FILE" -config "$CONFIG_FILE"
    echo -e "${GREEN}✅ CSR generated: $CSR_FILE${NC}"
    
    # Generate self-signed certificate
    echo -e "${YELLOW}📜 Generating self-signed certificate...${NC}"
    openssl x509 -req -in "$CSR_FILE" -signkey "$KEY_FILE" -out "$CERT_FILE" -days $VALIDITY_DAYS -extensions v3_req -extfile "$CONFIG_FILE"
    echo -e "${GREEN}✅ Self-signed certificate generated: $CERT_FILE${NC}"
    
    # Set proper permissions
    chmod 600 "$KEY_FILE"
    chmod 644 "$CERT_FILE"
    echo -e "${GREEN}✅ Set proper file permissions${NC}"
    
    # Display certificate information
    echo -e "${BLUE}📋 Certificate Information:${NC}"
    openssl x509 -in "$CERT_FILE" -text -noout | grep -E "(Subject:|Issuer:|Not Before|Not After)"
    
    echo -e "${GREEN}🎉 Self-signed certificate generation complete!${NC}"
}

# Function to show production certificate instructions
show_production_instructions() {
    echo -e "${BLUE}🌐 Production Certificate Instructions:${NC}"
    echo "=============================================="
    echo ""
    echo -e "${YELLOW}For production, you have several options:${NC}"
    echo ""
    echo -e "${GREEN}1. Let's Encrypt (Free, Automated):${NC}"
    echo "   - Install certbot: sudo apt install certbot"
    echo "   - Generate certificate: sudo certbot certonly --standalone -d yourdomain.com"
    echo "   - Certificates will be in: /etc/letsencrypt/live/yourdomain.com/"
    echo ""
    echo -e "${GREEN}2. Commercial CA (Paid, Professional):${NC}"
    echo "   - Buy certificate from: DigiCert, GlobalSign, Sectigo"
    echo "   - Upload certificate files to ssl/ directory"
    echo "   - Rename to: cert.pem and key.pem"
    echo ""
    echo -e "${GREEN}3. Cloud Provider (Managed):${NC}"
    echo "   - AWS Certificate Manager"
    echo "   - Google Cloud SSL"
    echo "   - Azure App Service Certificates"
    echo ""
    echo -e "${YELLOW}⚠️  Important Security Notes:${NC}"
    echo "   - Never commit private keys to version control"
    echo "   - Use strong passphrases for production keys"
    echo "   - Regularly renew certificates before expiration"
    echo "   - Monitor certificate expiration dates"
}

# Function to validate certificate
validate_certificate() {
    if [ -f "$CERT_FILE" ] && [ -f "$KEY_FILE" ]; then
        echo -e "${YELLOW}🔍 Validating certificate...${NC}"
        
        # Check certificate validity
        if openssl x509 -in "$CERT_FILE" -checkend 0 > /dev/null 2>&1; then
            echo -e "${GREEN}✅ Certificate is valid${NC}"
        else
            echo -e "${RED}❌ Certificate has expired${NC}"
            return 1
        fi
        
        # Check certificate and key match
        cert_md5=$(openssl x509 -noout -modulus -in "$CERT_FILE" | openssl md5)
        key_md5=$(openssl rsa -noout -modulus -in "$KEY_FILE" | openssl md5)
        
        if [ "$cert_md5" = "$key_md5" ]; then
            echo -e "${GREEN}✅ Certificate and key match${NC}"
        else
            echo -e "${RED}❌ Certificate and key do not match${NC}"
            return 1
        fi
        
        # Check certificate expiration
        expiry_date=$(openssl x509 -in "$CERT_FILE" -noout -enddate | cut -d= -f2)
        echo -e "${BLUE}📅 Certificate expires: $expiry_date${NC}"
        
        return 0
    else
        echo -e "${RED}❌ Certificate files not found${NC}"
        return 1
    fi
}

# Function to create certificate bundle
create_bundle() {
    echo -e "${YELLOW}📦 Creating certificate bundle...${NC}"
    
    if [ -f "$CERT_FILE" ]; then
        # Create full chain certificate (cert + intermediate + root)
        cat "$CERT_FILE" > "fullchain.pem"
        echo -e "${GREEN}✅ Certificate bundle created: fullchain.pem${NC}"
        echo -e "${YELLOW}ℹ️  For production, append intermediate and root certificates${NC}"
    else
        echo -e "${RED}❌ Certificate file not found${NC}"
        return 1
    fi
}

# Main execution
echo -e "${YELLOW}Choose certificate type:${NC}"
echo "1) Self-signed (Development)"
echo "2) Show production instructions"
echo "3) Validate existing certificate"
echo "4) Create certificate bundle"
echo "5) Exit"

read -p "Enter your choice (1-5): " choice

case $choice in
    1)
        generate_self_signed
        create_bundle
        echo ""
        echo -e "${GREEN}🚀 Next steps:${NC}"
        echo "1. Update nginx.conf to use SSL certificates"
        echo "2. Start your application with: make prod"
        echo "3. Access your forum at: https://localhost"
        echo "4. Accept the self-signed certificate warning in your browser"
        ;;
    2)
        show_production_instructions
        ;;
    3)
        validate_certificate
        ;;
    4)
        create_bundle
        ;;
    5)
        echo -e "${BLUE}👋 Goodbye!${NC}"
        exit 0
        ;;
    *)
        echo -e "${RED}❌ Invalid choice${NC}"
        exit 1
        ;;
esac

echo ""
echo -e "${BLUE}📚 Additional Resources:${NC}"
echo "- OpenSSL Documentation: https://www.openssl.org/docs/"
echo "- Let's Encrypt: https://letsencrypt.org/"
echo "- SSL Labs Test: https://www.ssllabs.com/ssltest/"
echo "- Mozilla SSL Config Generator: https://ssl-config.mozilla.org/"
