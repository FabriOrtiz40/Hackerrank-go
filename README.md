# HackerRank – Go Solutions

Repositorio con soluciones en **Go** para ejercicios de HackerRank.
El objetivo es practicar lógica, manipulación de strings y fundamentos del lenguaje Go.

---

## 🧩 Problemas resueltos

### 1. CamelCase
**Enlace:**  
https://www.hackerrank.com/challenges/camelcase/problem

#### Descripción
Dado un string en formato *camelCase*, se debe determinar cuántas palabras lo componen.

Reglas:
- La primera palabra está en minúsculas.
- Cada nueva palabra comienza con una letra mayúscula.

#### Enfoque
- Si el string no está vacío, existe al menos una palabra.
- Cada letra mayúscula indica el inicio de una nueva palabra.

#### Complejidad
- **Tiempo:** O(n)
- **Espacio:** O(1)

#### Ejemplo
```
saveChangesInTheEditor → 5
```

---

### 2. Caesar Cipher
**Enlace:**  
https://www.hackerrank.com/challenges/caesar-cipher-1/problem

#### Descripción
Implementación del cifrado César, que desplaza cada letra del alfabeto una cantidad fija de posiciones.

Reglas:
- Solo se cifran letras (`a-z`, `A-Z`).
- Los caracteres no alfabéticos se mantienen sin cambios.
- El desplazamiento es circular.
- El valor de rotación puede ser mayor que 26.

#### Enfoque
- Normalizar la rotación usando `k % 26`.
- Aplicar desplazamiento ASCII separado para mayúsculas y minúsculas.
- Mantener símbolos y caracteres especiales intactos.

#### Complejidad
- **Tiempo:** O(n)
- **Espacio:** O(n)

#### Ejemplo
```
Entrada:  middle-Outz, k=2
Salida:   okffng-Qwvb
```

---

## ▶️ Ejecución

Cada ejercicio está contenido en su propio directorio.

```bash
go run main.go
```

La entrada se realiza por `stdin`, siguiendo el formato de HackerRank.

---

## 📂 Estructura del repositorio

```
hackerrank-go/
├── camelcase/
│   └── main.go
├── caesar-cipher/
│   └── main.go
└── README.md
```

---

## 🎯 Objetivo del repositorio

- Practicar Go mediante resolución de problemas.
- Reforzar conceptos de strings, ASCII y control de flujo.
- Mantener soluciones claras, eficientes y listas para evaluación automática.

---

## 📌 Próximos pasos

- Agregar más ejercicios de HackerRank.
- Incorporar problemas de estructuras de datos y algoritmos.
- Comparar soluciones en Go vs otros lenguajes.
