<script lang="ts">
    import './layout.css';
    import favicon from '#lib/assets/favicon.svg';

    let {children, data} = $props();
</script>

<svelte:head>
    <link rel="icon" href={favicon}/>
</svelte:head>
<header>
    <a href="/">Home</a>
    {#if data.user}
        <a href="/places">Places</a>
        <a href="/visits">Visits</a>
        <a href="/users">Users</a>
        <form action="/places/search/" method="get">
            <input type="search" placeholder="Search for a place" name="q">
            <button>Search</button>
        </form>
        <form action="/account?/logout" method="POST">
            <button>Logout</button>
        </form>
    {/if}
</header>
{@render children()}
