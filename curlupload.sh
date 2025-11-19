curl -i -X POST \
   -H "Content-Type:application/x-gzip" \
   -T "./docs-refs_heads_main-api-guidelines.tar.gz" \
 'http://localhost:8080/api/upload/gzip-extract'