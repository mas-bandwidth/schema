package schema.scalaport

import java.nio.file.{Files, Path}
import java.util.ServiceLoader
import scala.jdk.CollectionConverters.*

trait Surface:
  def name: String
  def run(manifest: Path, output: Path): Unit

object Driver:
  def manifestRows(path: Path): Vector[Vector[String]] =
    Files.readAllLines(path).asScala.iterator.map(_.trim)
      .filter(line => line.nonEmpty && !line.startsWith("#"))
      .map(_.split("\\s+").toVector).toVector

  def main(args: Array[String]): Unit =
    val surfaces = ServiceLoader.load(classOf[Surface]).iterator.asScala.toVector
    val byName = surfaces.map(s => s.name -> s).toMap
    require(byName.size == surfaces.size, "duplicate conformance surface")
    args.toList match
      case _ :: "list" :: Nil => byName.keys.toList.sorted.foreach(println)
      case manifest :: name :: out :: Nil =>
        byName.get(name) match
          case Some(surface) => surface.run(Path.of(manifest), Files.createDirectories(Path.of(out)))
          case None => sys.exit(2)
      case _ => throw new IllegalArgumentException("driver <manifest> list | <surface> <outdir>")
