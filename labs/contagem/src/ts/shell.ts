function input() { return ""; }
export {};

// ADD!
function count(vet: number[], value: number): number {
    // DEL!
    let count = 0;
    for (let elem of vet)
        if (elem === value)
            count++;
    return count;
    // ACT!
    // return 0;
}

function sum(vet: number[]): number {
    // DEL!
    let sum = 0;
    for (let value of vet)
        sum += Math.abs(value);
    return sum;
    // ACT!
    // return 0;
}

function average(vet: number[]): number {
    // DEL!
    return sum(vet) / vet.length;
    // ACT!
    // return 0;
}

function more_men(vet: number[]): string {
    // DEL!
    let count_men = 0;
    let count_women = 0;
    for (let elem of vet) {
        if (elem > 0)
            count_men += 1;
        else
            count_women += 1;
    }
    if (count_men == count_women)
        return "draw";
    return count_men > count_women ? "men" : "women";
    // ACT!
    // return "";
}

function half_compare(vet: number[]): string {
    // DEL!
    let size = vet.length;
    let sum_first = 0;
    let sum_second = 0;
    for (let i = 0; i < size; i++) {
        if (i < size / 2)
            sum_first += Math.abs(vet[i]);
        else
            sum_second += Math.abs(vet[i]);
    }
    if (sum_first == sum_second)
        return "draw";
    return sum_first > sum_second ? "first" : "second";
    // ACT!
    // return "";
}

function sex_battle(vet: number[]): string {
    // DEL!
    let count_men = 0;
    let sum_men = 0;
    let count_women = 0;
    let sum_women = 0;

    for (let elem of vet) {
        if (elem > 0) {
            count_men += 1;
            sum_men += elem;
        } else {
            count_women += 1;
            sum_women += -elem;
        }
    }

    let average_men = sum_men / count_men;
    let average_women = sum_women / count_women;
    if (average_men == average_women)
        return "draw";
    return average_men > average_women ? "men" : "women";
    // ACT!
    // return "";
}

function main() {
    while (true) {
        let line = input();
        console.log("$" + line);

        let args = line.split(" ");
        let cmd = args[0];

        if      (cmd === "end")          { break;                                             }
        else if (cmd === "count")        { console.log(count(to_vet(args[1]), +args[2]));     }
        else if (cmd === "sum")          { console.log(sum(to_vet(args[1])));                 }
        else if (cmd === "average")      { console.log(average(to_vet(args[1]))?.toFixed(2)); }
        else if (cmd === "more_men")     { console.log(more_men(to_vet(args[1])));            }
        else if (cmd === "half_compare") { console.log(half_compare(to_vet(args[1])));        }
        else if (cmd === "sex_battle")   { console.log(sex_battle(to_vet(args[1])));          }
        else                             { console.log("fail: comando invalido");             }
    }
}

// Função auxiliar para converter de string para vetor
// "[1,2,3,4]" para [1, 2, 3, 4]
function to_vet(token: string): number[] {
    let size = token.length;
    let inside = token.substring(1, size - 1);
    return inside === "" ? [] : inside.split(",").map(x => +x)
}


main()
