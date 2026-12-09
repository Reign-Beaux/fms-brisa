1. El proyecto no debe tener auth completo solo debe llenar la tabla de usuarios y el login es un combo-box donde se seleccionará el usuario con el que se desea ingresar, por parte de la seguridad no debes preocuparte se explica en el documento TECHNICAL_DOCUMENTATION.md.
2. El proyecto debe contar catálogo de bancos.
3. Cada usuario debe poder dar de alta cuentas bancarias el monto de la cuenta debe ser calculado con la tabla del punto 4
4. Las cuentas bancarias deben tener una tabla donde se registre cada movimiento realizado(especificar si es ingreso o egreso, y, el tipo de movimiento que es la tabla del punto 5)
5. Los movimientos de cuenta debe tener un catálogo de tipo de movimiento (Egreso por Retiro en Cajero, Ingreso por nómina, Ingreso por transferencia, Egreso por transferencia, etc.)
6. Cada usuario debe poder dar de alta TDC de cada banco
7. Tambien debe existir un catatálogo para los mivimientos de las tarjetas(tal vez solo deba ser un catálogo el cual con alguna columna se pueda identificar si pertenecen a movimientos de cuentas bancarias o de TDC)
8. Tambien debe haber un tabla donde se diga si se tiene dinero en efectivo y de donde proviene en caso de que por ejemplo hagamos una transferencia de $1,000.00 y al otro mes lo paguen en efectivo, sepamos que en nuestra caja fisica tenemos esos mil pesos por que nos pagaron lo que nos debian.
   - El efectivo se maneja como una cuenta llamada "Caja física", con la misma lógica que una cuenta bancaria: su saldo se calcula con sus movimientos (ingresos y egresos) y se concilia contra lo que se tiene realmente (punto 10).
   - La Caja física no tiene dueño: es de ambos usuarios. Cada movimiento sí registra qué usuario lo capturó.
   - Las cuentas tienen un tipo (bancaria o efectivo); el banco solo es obligatorio en las cuentas bancarias.
   - Los movimientos de la Caja física no usan el catálogo de tipos de movimiento: cada uno lleva una descripción capturada a mano.
   - Los movimientos de una cuenta nunca generan movimientos en otra: un retiro en cajero es solo un egreso de la cuenta bancaria (el efectivo puede gastarse sin pasar por la Caja física). Si ese efectivo se guarda en la Caja física, se captura aparte como un ingreso de la caja. Esto aplica a todas las cuentas, con una sola excepción:
   - Pago de TDC: el único movimiento que afecta en cadena. Al capturar en una cuenta un egreso de tipo "Egreso por Pago a TDC" se indica la TDC destinataria, y eso genera el pago correspondiente en esa TDC. La TDC puede ser del mismo banco que la cuenta o de otro (por ejemplo, desde la cuenta 'Nu Bank' se paga la TDC 'One Up' de 'Banorte'). Si el egreso se corrige o se borra, el pago en la TDC se corrige o se borra igual, para que nunca queden desfasados.
   - La Caja física nunca paga una TDC ni regresa dinero a una cuenta bancaria: sus egresos son solo gastos (casa, compras del momento, comida, etc.).
   - Los movimientos registran lo que ya pasó en el mundo real; se pueden corregir o borrar libremente para arreglar errores de captura (por ejemplo, 23000 capturado en vez de 2300).
   - El monto de cada movimiento se guarda con signo: positivo = ingreso, negativo = egreso.
9. El proyecto debe mostrar un apartado para ver el rayado diario de ingresos y egresos todos vinculados a los movimientos bancarios y de efectivo, tambien en el rayado se debe mostrar cuanto es el gasto total de cada tarjeta y al darle click a la tarjeta se desglosa el detalle de cada gasto de la tarjeta
10. También se debe mostrar en alguna parte de forma calculada cuanto se tiene actualmente en las cuentas y en otra ingresar manualmente cuanto se tiene realmente en las cuentas de bancos la diferencia siempre debe ser cero para saber que no falta anotar algo. Solo se concilian las cuentas bancarias y la Caja física (lo ahorrado); las TDC no se concilian porque son deuda.
11. Los catálogos se comparten Pero cada usuario da de alta sus propias cuentas de banco y sus propias TDC, pero, es todos los movimientos son en conjunto por que esto es para llevar mi gasto familiar con el de mi esposa
12. El efectivo se puede usar cuando se necesite: se puede tomar una parte o todo el efectivo disponible para cubrir un egreso (por ejemplo, si hay 2300 en efectivo y se le dan 2000 a Brenda en la quincena para los gastos de la casa, se toman esos 2000 del total). Siempre debe quedar registrado cada monto en efectivo, de dónde entró y a qué se destinó lo que salió. Cada salida es un egreso de la Caja física por el monto que se toma, con su descripción, y el saldo baja en ese monto (en el ejemplo quedan 300).
13. Debe existir un catálogo compartido de servicios (por ejemplo Izzi, internet, gas) para los pagos de servicio y los domiciliados: un movimiento de cuenta o de TDC que sea un pago de servicio o domiciliado indica a qué servicio corresponde.
14. No se puede borrar un banco, servicio, tipo de movimiento, cuenta o TDC que ya tenga movimientos. El pago de TDC que nace de un egreso de cuenta solo se corrige o se borra desde la cuenta, no desde la TDC. El rayado (punto 9) se consulta por mes.


Como guia debe analizar ASSET.xlsx
