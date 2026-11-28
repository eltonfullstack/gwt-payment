# API Payments

## Descrição

API de gerenciamento e processamento de pagamentos desenvolvida em Go, utilizando o Asaas como gateway de pagamento e PostgreSQL para persistência dos dados.

A aplicação utiliza inicialmente o PIX como método de pagamento, permitindo criar cobranças, consultar pagamentos, solicitar cancelamentos e estornos, além de receber atualizações por Webhooks.

## Objetivo

Desenvolver uma aplicação de pagamentos aplicando conceitos e práticas de desenvolvimento backend com Go, com foco em arquitetura de software, integrações externas, persistência de dados, concorrência e processamento assíncrono.

O projeto também tem como objetivo aprofundar conhecimentos em sistemas distribuídos e processamento de eventos.

## Funcionalidades

- Criação de pagamentos PIX.
- Consulta de pagamentos.
- Cancelamento de pagamentos.
- Solicitação de estornos.
- Integração com a API do Asaas.
- Recebimento e processamento de Webhooks.
- Controle de idempotência.
- Atualização dos estados dos pagamentos.
- Processamento assíncrono de eventos.

## Arquitetura

A aplicação segue os princípios da **Arquitetura Hexagonal (Ports and Adapters)**, com separação entre domínio, casos de uso, contratos e infraestrutura.

Também aplica conceitos de Clean Architecture e Domain-Driven Design (DDD), mantendo as regras de negócio independentes de tecnologias externas.

## Tecnologias

- **Go:** linguagem de programação.
- **net/http:** servidor e handlers HTTP.
- **PostgreSQL:** banco de dados relacional.
- **pgx:** driver de acesso ao PostgreSQL.
- **Asaas API:** gateway de pagamentos.
- **Asaas Webhooks:** recebimento de eventos.
- **Docker:** ambiente de desenvolvimento.

## Conceitos e práticas aplicados

- Structs, Interfaces, Constructors e Receivers.
- Arquitetura Hexagonal e injeção de dependências.
- Goroutines, Channels, Select e WaitGroup.
- Context, cancelamento e gerenciamento de timeout.
- Tratamento e propagação de erros.
- Idempotência.
- TraceId e CorrelationId.
- Processamento assíncrono e concorrente.

## Método de pagamento

A primeira versão contempla exclusivamente **PIX**, com possibilidade de evolução para outros métodos de pagamento futuramente.

## Ambiente

A integração com o Asaas será realizada inicialmente utilizando o ambiente Sandbox.