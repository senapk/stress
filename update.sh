#!/bin/bash

find . -type d -name "__pycache__" -exec rm -rf {} +

# abort if we get any error
set -e 
echo "Verificando indexer"
tko build indexer README.md base
echo "Atualizando Readmes"
find base -type f -name "README.md" -exec sh -c '
  cd "$(dirname "{}")" &&
  tko build drafts &&
  tko build mdpp &&
  [ -f local.sh ] && sh local.sh
' \;
echo "Fim"
