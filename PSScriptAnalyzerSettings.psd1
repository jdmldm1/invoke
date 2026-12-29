@{
    ExcludeRules = @(
        # invoke.ps1 is an interactive shell profile and build.ps1 a console build script: both print
        # coloured status for a person at the terminal.
        'PSAvoidUsingWriteHost'
        # Prompt and completer code must never throw into the user's shell.
        'PSAvoidUsingEmptyCatchBlock'
        # Prompt state is shared with the host session between prompts.
        'PSAvoidGlobalVars'
        # Register-ArgumentCompleter script blocks must declare the positional parameters they ignore.
        'PSReviewUnusedParameter'
        # Set-Opacity, Set-Acrylic and Set-Solid only change this terminal window's look.
        'PSUseShouldProcessForStateChangingFunctions'
    )
}
