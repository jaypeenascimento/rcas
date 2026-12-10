# RCAS (RUDIMENTAR Content Addressable Storage)

Esse projeto implementa um Content Addressable Storage Rudimentar.
Eu ouvi por cima sobre como funciona um CAS, mas nao os estudei a fundo.

Essa implementacao eh rudimentar e feita da maneira mais simples que eu acredito funcionar
para que eu possa estudar e tentar replicar o conceito antes de qualquer estudo mais formal.

## Funcionalidades
1. Hash()
  - Calcula o Hash de cada arquivo de uma pasta recursivamente.
    - a. Para BLOBs, calcula o hash.
    - b. Para pastas, calcula um hash da concatenacao dos arquivos da pasta (Ordenados alfabeticamente).
  - Salva em um JSON estruturado os arquivos por tipo.
  - a. Para arquivos:
    - Key: Nome do arquivo
    - Value: Hash
  - b. Para pastas:
    - Key: Nome da pasta
    - Value: Objeto
      - Hash: String (Hash concatenada dos arquivos).
      - Itens: []Arquivo

2. Compact()
  - Recursivamente compacta os arquivos do path.
  - Pastas nao sao compactadas, apenas arquivos puros.
  - Arquivos compactados tem o nome do hash calculado.
  - Sao os arquivos BLOB guardados e que serao baixados pelos clientes.
  - (!!!) Os clientes depois tem que baixar o blob via release, mas entender como
  posicionar os arquivos de alguma maneira.

3. Diff(release, []hashs)
  - Compara os array de hashs com uma release.
  - Retorna quais hashs faltam/sobram.

