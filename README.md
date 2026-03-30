# Multithreading - Busca CEP

## Descricao

Sistema em Go que busca o endereco mais rapido entre duas APIs de CEP (BrasilAPI e ViaCEP), aceitando apenas a resposta da API que responder primeiro. Timeout de 1 segundo.

## Requisitos

- Docker e Docker Compose

## Como executar

```bash
# Com CEP padrao (01153000)
docker compose up --build

# Com CEP customizado (Linux/Mac)
CEP=80420210 docker compose up --build

# Com CEP customizado (Windows PowerShell)
$env:CEP="80420210"; docker compose up --build
```

Ou via Docker direto:

```bash
docker build -t multithreading .
docker run --rm multithreading 01153000
docker run --rm multithreading 80420210
```

## Como testar

```bash
# Via Docker direto (funciona em qualquer OS)
docker run --rm multithreading 01001000
docker run --rm multithreading 80420210
docker run --rm multithreading 30130000
```

## Uso

O sistema recebe um CEP como argumento, faz requisicoes simultaneas para BrasilAPI e ViaCEP, e exibe o resultado da API que responder primeiro.

Saida esperada:
```
API mais rapida: ViaCEP

Endereco:
{
  "cep": "01001-000",
  "logradouro": "Praca da Se",
  "bairro": "Se",
  "localidade": "Sao Paulo",
  "uf": "SP"
  ...
}
```

Em caso de timeout (>1s), exibe erro:
```
Erro: timeout - nenhuma API respondeu em 1 segundo
```
