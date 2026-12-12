# RCAS (Rudimentar Content Addressable Storage)

Este projeto implementa um Content Addressable Storage rudimentar.
Eu ouvi por cima sobre como funciona um CAS, mas não o estudei a fundo.

Esta implementação é rudimentar e foi feita da maneira mais simples que acredito funcionar,
para que eu possa estudar e tentar replicar o conceito antes de qualquer estudo mais formal.

## Funcionalidades
1. `Hash()`
  - Calcula o hash de cada arquivo de uma pasta recursivamente.
    - a. Para BLOBs, calcula o hash.
    - b. Para pastas, calcula um hash da concatenação dos arquivos da pasta (ordenados alfabeticamente).
  - Salva os arquivos por tipo em um JSON estruturado:
    - a. Para arquivos:
      - Key: Nome do arquivo
      - Value: Hash
    - b. Para pastas:
      - Key: Nome da pasta
      - Value: Objeto
        - Hash: String (hash concatenado dos arquivos).
        - Itens: []Arquivo

2. `Compact()`
  - Compacta recursivamente os arquivos do path.
  - Pastas não são compactadas, apenas arquivos puros.
  - Arquivos compactados têm o nome do hash calculado.
  - São os arquivos BLOB guardados que serão baixados pelos clientes.
  - (!!!) Os clientes depois precisam baixar o BLOB via release, mas ainda falta entender como posicionar os arquivos de alguma maneira.

3. `Diff(release, []hashs)`
  - Compara o array de hashes com uma release.
  - Retorna quais hashes faltam ou sobram.
