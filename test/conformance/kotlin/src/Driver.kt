package schema.kotlin

import java.nio.file.Files
import java.nio.file.Path
import java.util.ServiceLoader
import kotlin.system.exitProcess

/** One provider per independently owned table conformance surface. */
interface Surface {
    val name: String
    fun run(manifest: Path, output: Path)
}

fun manifestRows(manifest: Path): List<List<String>> =
    Files.readAllLines(manifest).map { it.trim() }
        .filter { it.isNotEmpty() && !it.startsWith("#") }
        .map { it.split(Regex("\\s+")) }

fun main(args: Array<String>) {
    require(args.size in 2..3) { "driver <manifest> list | <surface> <outdir>" }
    val surfaces = ServiceLoader.load(Surface::class.java).toList()
    val byName = surfaces.associateBy { it.name }
    check(byName.size == surfaces.size) { "duplicate conformance surface" }
    if (args.size == 2 && args[1] == "list") {
        byName.keys.sorted().forEach(::println)
        return
    }
    require(args.size == 3)
    val surface = byName[args[1]] ?: exitProcess(2)
    surface.run(Path.of(args[0]), Files.createDirectories(Path.of(args[2])))
}
