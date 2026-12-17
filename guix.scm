(use-modules ((guix licenses)
              #:prefix license:)
             (guix packages)
             (guix utils)
             (guix gexp)
             (gnu packages golang)

             (guix build-system go))

(package
  (name "form.mcbe.wtf")
  (version "0.2.0")
  (source
   (local-file (dirname (current-filename))
               #:recursive? #t))
  (build-system go-build-system)
  (arguments
   (list
    #:install-source? #f
    #:import-path "form.mcbe.wtf"))
  (home-page "https://form.mcbe.wtf/")
  (synopsis "Handle game requests for minecraft speedrun series")
  (description
   "This allows Handle game requests for minecraft speedrun series.")
  (license license:expat))

