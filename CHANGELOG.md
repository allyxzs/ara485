# Changelog

## 1.0.0 — 2026-12-14

- Primeira versão do ARA 485 ArrumaDownloads: triagem de pasta de
  downloads por tipo, idade e tamanho, sempre dry-run primeiro.
- Plano reversível em manifesto JSON; aplicar/desfazer só com
  `--confirmar`, nunca apagando nem sobrescrevendo (colisão renomeia).
- Parede de escaninhos de correio em 127.0.0.1:4850 (web só planeja).
- Demo fictícia determinística, gráfico SVG e testes em Go (stdlib).
