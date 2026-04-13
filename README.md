# 📊 Dashboard de Viagens Corporativas

Sistema de análise e visualização de despesas com viagens corporativas, desenvolvido com **Next.js 14**, **TypeScript**, **Tailwind CSS** e **Chart.js**.

## 🚀 Tecnologias

- **Next.js 14** (App Router)
- **TypeScript**
- **Tailwind CSS**
- **Chart.js** + React Chart.js 2
- **Excel (XLSX)** para processamento de dados

## 📁 Estrutura do Projeto
```
dashboard-viagens/
├── app/                      # Páginas Next.js (App Router)
│   ├── hotel/               # Dashboard Hotel
│   ├── aereo/               # Dashboard Aéreo
│   ├── carro/               # Dashboard Carro
│   ├── rodoviario/          # Dashboard Rodoviário
│   └── page.tsx             # Home (Overview)
│
├── components/
│   ├── layout/              # Componentes de layout
│   │   ├── CategoryBar.tsx  # Barra lateral vertical
│   │   ├── Sidebar.tsx      # Menu de navegação
│   │   └── DashboardLayout.tsx
│   ├── cards/               # Componentes de cards
│   │   ├── KPICard.tsx      # Card de métricas
│   │   └── KPIGrid.tsx      # Grid de KPIs
│   └── charts/              # Componentes de gráficos
│       ├── BarChart.tsx     # Gráfico de barras
│       └── ChartPanel.tsx   # Container de gráfico
│
├── data/
│   ├── excel/               # Arquivos Excel fonte
│   └── json/                # Dados processados (JSON)
│
├── scripts/
│   └── convert-geral-excel-to-json.js  # Script de conversão
│
├── types/
│   └── dashboard.ts         # TypeScript types
│
└── lib/
    └── utils.ts             # Funções utilitárias
```

## 🎨 Categorias

O dashboard possui 4 categorias com cores próprias:

- 🏨 **Hotel** (Azul): Análise de hospedagens
- ✈️ **Aéreo** (Roxo): Análise de passagens aéreas
- 🚗 **Carro** (Verde): Análise de locação de veículos
- 🚌 **Rodoviário** (Laranja): Análise de transporte rodoviário

## 🔧 Como Usar

### 1. Instalar dependências
```bash
npm install
```

### 2. Adicionar dados

Coloque seu arquivo Excel em `data/excel/geral.xlsx`

### 3. Processar dados
```bash
npm run convert
```

### 4. Rodar o projeto
```bash
npm run dev
```

Acesse: `http://localhost:3000`

## 📊 Funcionalidades

✅ Dashboard interativo com gráficos  
✅ KPIs em tempo real  
✅ Filtros por período e cliente  
✅ Navegação entre categorias  
✅ Responsivo (desktop e mobile)  
✅ Processamento automático de Excel  
✅ Exportação de dados (planejado)  

## 🎯 Páginas

- **/** - Home com overview de todas as categorias
- **/hotel** - Dashboard completo de hospedagens
- **/aereo** - Dashboard de passagens aéreas
- **/carro** - Dashboard de locação de veículos
- **/rodoviario** - Dashboard de transporte rodoviário

## 📝 Scripts Disponíveis
```bash
npm run dev        # Iniciar servidor de desenvolvimento
npm run build      # Build para produção
npm run start      # Iniciar servidor de produção
npm run convert    # Converter Excel para JSON
npm run lint       # Executar linter
```

## 🎨 Design System

O projeto utiliza variáveis CSS customizadas para fácil manutenção:

- Cores por categoria
- Paleta neutra consistente
- Tipografia Inter
- Espaçamentos padronizados
- Componentes reutilizáveis

## 📄 Licença

Este projeto é privado e de uso interno.

---

Desenvolvido com ❤️ para análise de viagens corporativas